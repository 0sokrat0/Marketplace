package integration_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/0sokrat0/marketplace/internal/controller/restapi/v1/request"
	"github.com/0sokrat0/marketplace/internal/controller/restapi/v1/response"
	"github.com/0sokrat0/marketplace/internal/entity"
)

func productRequest(p *response.Product) request.Product {
	return request.Product{
		Name:          p.Name,
		Description:   p.Description,
		ImageFileName: p.ImageFileName,
		Price:         p.Price,
		CategoryID:    p.CategoryID,
		Stock:         p.Stock,
		PackSize:      p.PackSize,
		IsAvailable:   p.IsAvailable,
	}
}

func newProduct(name string, price float64, categoryID, stock int) request.Product {
	return request.Product{Name: name, Price: price, CategoryID: categoryID, Stock: stock, IsAvailable: true}
}

func TestOrdinaryUserCannotUseAdminEndpoints(t *testing.T) {
	s := newShop(t)

	user := s.signUp("buyer")
	for _, c := range []struct {
		method, path string
		body         any
	}{
		{http.MethodPost, "/api/Product", newProduct("Товар", 1, 1, 1)},
		{http.MethodPut, "/api/Product/1", newProduct("Товар", 1, 1, 1)},
		{http.MethodPost, "/api/Category", request.Category{Name: "Игры"}},
		{http.MethodPost, "/api/PickupPoint", request.PickupPoint{Name: "ПВЗ", Address: "Москва"}},
		{http.MethodDelete, "/api/PickupPoint/1", nil},
		{http.MethodGet, "/api/Order", nil},
		{http.MethodGet, "/api/Order/1", nil},
		{http.MethodPut, "/api/Order/1/Status", request.Status{Status: entity.StatusCancelled}},
		{http.MethodDelete, "/api/Review/1", nil},
	} {
		expectStatus(t, user.status(c.method, c.path, c.body), http.StatusForbidden)
	}
}

func TestAdminCreatesEditsAndWithdrawsProduct(t *testing.T) {
	s := newShop(t)
	admin, user := s.admin(), s.signUp("buyer")
	created := send[response.Product](admin, http.MethodPost, "/api/Product", newProduct("Новый товар", 500, 1, 5))
	path := fmt.Sprintf("/api/Product/%d", created.ID)
	send[response.Cart](user, http.MethodPost, "/api/Cart/Items", toCart(created.ID, 1))

	edit := productRequest(&created)
	edit.Price, edit.IsAvailable = 550, false
	edited := send[response.Product](admin, http.MethodPut, path, edit)
	expectEqual(t, edited.Price, 550.0)
	expectEqual(t, edited.CanBuy, false)
	expectStatus(t, user.status(http.MethodPost, "/api/Cart/Items", toCart(created.ID, 1)), http.StatusBadRequest)
}

func TestAdminChangesStock(t *testing.T) {
	s := newShop(t)
	admin := s.admin()
	path := fmt.Sprintf("/api/Product/%d", outOfStock)
	current := get[response.Product](admin, path)
	edit := productRequest(&current)
	edit.Stock = 7
	edited := send[response.Product](admin, http.MethodPut, path, edit)
	expectEqual(t, edited.Stock, 7)
	expectEqual(t, edited.CanBuy, true)
}

func TestInvalidProductDataIsRejected(t *testing.T) {
	s := newShop(t)
	admin := s.admin()
	zeroPack := 0
	badPack := newProduct("Упаковка", 1, 1, 1)

	badPack.PackSize = &zeroPack
	for _, request := range []request.Product{
		newProduct("Минус", -1, 1, 1),
		newProduct("Склад", 1, 1, -1),
		newProduct("Категория", 1, 99, 1),
		newProduct("  ", 1, 1, 1),
		badPack,
	} {
		expectStatus(t, admin.status(http.MethodPost, "/api/Product", request), http.StatusBadRequest)
	}

	expectStatus(t, admin.status(http.MethodPut, "/api/Product/999", newProduct("Нет", 1, 1, 1)), http.StatusNotFound)
}

func TestAdminManagesCategoriesDuplicateIsConflict(t *testing.T) {
	s := newShop(t)
	admin := s.admin()
	created := send[response.Category](admin, http.MethodPost, "/api/Category", request.Category{Name: "Книги"})
	expectStatus(t, admin.status(http.MethodPost, "/api/Category", request.Category{Name: "Книги"}), http.StatusConflict)

	renamed := send[response.Category](admin, http.MethodPut, fmt.Sprintf("/api/Category/%d", created.ID), request.Category{Name: "Игры"})
	expectEqual(t, renamed.Name, "Игры")
	expectStatus(t, admin.status(http.MethodPut, "/api/Category/999", request.Category{Name: "Нет"}), http.StatusNotFound)
	expectStatus(t, admin.status(http.MethodPost, "/api/Category", request.Category{Name: " "}), http.StatusBadRequest)
}

func TestAdminManagesPickupPointsUsedPointCannotBeDeleted(t *testing.T) {
	s := newShop(t)
	admin := s.admin()
	placeOrder(s.signUp("buyer"), buyNowPickup(cable, 1))
	expectStatus(t, admin.status(http.MethodDelete, fmt.Sprintf("/api/PickupPoint/%d", pickupPoint), nil), http.StatusConflict)

	created := send[response.PickupPoint](admin, http.MethodPost, "/api/PickupPoint", request.PickupPoint{Name: "ПВЗ Новый", Address: "Москва, ул. Новая, 1"})
	path := fmt.Sprintf("/api/PickupPoint/%d", created.ID)
	updated := send[response.PickupPoint](admin, http.MethodPut, path, request.PickupPoint{Name: "ПВЗ Новый", Address: "Москва, ул. Новая, 2"})
	expectEqual(t, updated.Address, "Москва, ул. Новая, 2")
	expectStatus(t, admin.status(http.MethodDelete, path, nil), http.StatusNoContent)
	expectStatus(t, admin.status(http.MethodDelete, path, nil), http.StatusNotFound)
	expectStatus(t, admin.status(http.MethodPost, "/api/PickupPoint", request.PickupPoint{Name: "ПВЗ"}), http.StatusBadRequest)
}

func TestAdminChangesOrderStatusAndSeesAllOrders(t *testing.T) {
	s := newShop(t)
	admin := s.admin()
	order := placeOrder(s.signUp("buyer"), buyNowPickup(cable, 1))
	path := fmt.Sprintf("/api/Order/%d/Status", order.ID)

	updated := send[response.Order](admin, http.MethodPut, path, request.Status{Status: "В обработке"})
	expectEqual(t, updated.Status, "В обработке")
	expectStatus(t, admin.status(http.MethodPut, path, request.Status{Status: "Потерян"}), http.StatusBadRequest)
	expectStatus(t, admin.status(http.MethodPut, "/api/Order/999/Status", request.Status{Status: "Получен"}), http.StatusNotFound)

	var found bool
	for _, o := range get[[]response.OrderSummary](admin, "/api/Order") {
		found = found || o.ID == order.ID && o.UserLogin == "buyer"
	}

	expectEqual(t, found, true)
	expectEqual(t, get[response.Order](admin, fmt.Sprintf("/api/Order/%d", order.ID)).ID, order.ID)
}

func TestAdminDeletesIncorrectReview(t *testing.T) {
	s := newShop(t)
	review := rate(s.signUp("buyer"), 1)
	path := fmt.Sprintf("/api/Review/%d", review.ID)
	expectStatus(t, s.admin().status(http.MethodDelete, path, nil), http.StatusNoContent)
	expectEqual(t, len(get[[]response.Review](s.guest(), reviewPath(mug))), 0)
	expectStatus(t, s.admin().status(http.MethodDelete, path, nil), http.StatusNotFound)
}
