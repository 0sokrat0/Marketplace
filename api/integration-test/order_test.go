package integration_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/0sokrat0/marketplace/internal/controller/restapi/v1/request"
	"github.com/0sokrat0/marketplace/internal/controller/restapi/v1/response"
	"github.com/0sokrat0/marketplace/internal/entity"
)

func buyNowPickup(productID, quantity int) request.CreateOrder {
	point := pickupPoint

	return request.CreateOrder{
		DeliveryMethod: entity.Pickup,
		PickupPointID:  &point,
		BuyNow:         &request.OrderItem{ProductID: productID, Quantity: quantity},
	}
}

func cartPickup() request.CreateOrder {
	point := pickupPoint

	return request.CreateOrder{DeliveryMethod: entity.Pickup, PickupPointID: &point}
}

func buyNowDelivery(productID int, address string) request.CreateOrder {
	return request.CreateOrder{
		DeliveryMethod: entity.Delivery,
		Address:        address,
		BuyNow:         &request.OrderItem{ProductID: productID, Quantity: 1},
	}
}

func placeOrder(c *client, checkout request.CreateOrder) response.Order {
	return send[response.Order](c, http.MethodPost, "/api/Order", checkout)
}

func stockOf(s *shop, productID int) int {
	return get[response.Product](s.guest(), fmt.Sprintf("/api/Product/%d", productID)).Stock
}

func TestDeliveryBelowThresholdIsRejectedPickupIsAccepted(t *testing.T) {
	s := newShop(t)
	user := s.signUp("buyer")
	expectStatus(t, user.status(http.MethodPost, "/api/Order", buyNowDelivery(cable, "Москва, ул. Пушкина, 1")), http.StatusBadRequest)
	placeOrder(user, buyNowPickup(cable, 1))
}

func TestDeliveryAtOrAboveThresholdIsAccepted(t *testing.T) {
	s := newShop(t)
	order := placeOrder(s.signUp("buyer"), buyNowDelivery(lamp, "Москва, ул. Пушкина, 1"))
	expectEqual(t, order.DeliveryMethod, entity.Delivery)
	expectEqual(t, order.Destination, "Москва, ул. Пушкина, 1")
}

func TestDeliveryNeedsAddressAndPickupNeedsExistingPoint(t *testing.T) {
	s := newShop(t)
	user := s.signUp("buyer")
	expectStatus(t, user.status(http.MethodPost, "/api/Order", buyNowDelivery(lamp, "")), http.StatusBadRequest)

	missing, unknown := buyNowPickup(cable, 1), buyNowPickup(cable, 1)
	missing.PickupPointID = nil
	*unknown.PickupPointID = 999

	expectStatus(t, user.status(http.MethodPost, "/api/Order", missing), http.StatusBadRequest)
	expectStatus(t, user.status(http.MethodPost, "/api/Order", unknown), http.StatusBadRequest)

	invalid := buyNowPickup(cable, 1)
	invalid.DeliveryMethod = "Курьер"
	expectStatus(t, user.status(http.MethodPost, "/api/Order", invalid), http.StatusBadRequest)
}

func TestCartCheckoutDecreasesStockAndClearsCart(t *testing.T) {
	s := newShop(t)
	user := s.signUp("buyer")
	send[response.Cart](user, http.MethodPost, "/api/Cart/Items", toCart(cable, 2))

	order := placeOrder(user, cartPickup())
	expectEqual(t, order.Total, 620.0)
	expectEqual(t, order.Status, entity.StatusPlaced)
	expectEqual(t, len(get[response.Cart](user, "/api/Cart").Items), 0)
	expectEqual(t, stockOf(s, cable), 98)
}

func TestBuyNowDoesNotTouchCart(t *testing.T) {
	s := newShop(t)
	user := s.signUp("buyer")
	send[response.Cart](user, http.MethodPost, "/api/Cart/Items", toCart(mug, 1))
	placeOrder(user, buyNowPickup(cable, 1))
	expectEqual(t, len(get[response.Cart](user, "/api/Cart").Items), 1)
}

func TestOutOfStockWithdrawnOrTooManyCannotBeOrdered(t *testing.T) {
	s := newShop(t)

	user := s.signUp("buyer")
	for _, request := range []request.CreateOrder{
		buyNowPickup(outOfStock, 1),
		buyNowPickup(withdrawn, 1),
		buyNowPickup(speaker, 99),
		buyNowPickup(cable, 0),
	} {
		expectStatus(t, user.status(http.MethodPost, "/api/Order", request), http.StatusBadRequest)
	}

	expectStatus(t, user.status(http.MethodPost, "/api/Order", buyNowPickup(999, 1)), http.StatusNotFound)
}

func TestEmptyCartCannotBeOrdered(t *testing.T) {
	s := newShop(t)
	expectStatus(t, s.signUp("buyer").status(http.MethodPost, "/api/Order", cartPickup()), http.StatusBadRequest)
}

func TestOrderKeepsPriceAtPurchase(t *testing.T) {
	s := newShop(t)
	user, admin := s.signUp("buyer"), s.admin()
	old := placeOrder(user, buyNowPickup(speaker, 2))
	expectEqual(t, old.Total, 4980.0)

	current := get[response.Product](admin, fmt.Sprintf("/api/Product/%d", speaker))
	cheaper := productRequest(&current)
	cheaper.Price = 1500
	send[response.Product](admin, http.MethodPut, fmt.Sprintf("/api/Product/%d", speaker), cheaper)

	fresh := placeOrder(user, buyNowPickup(speaker, 2))
	expectEqual(t, fresh.Total, 3000.0)

	reread := get[response.Order](user, fmt.Sprintf("/api/Order/My/%d", old.ID))
	expectEqual(t, reread.Total, 4980.0)
	expectEqual(t, reread.Items[0].UnitPrice, 2490.0)
}

func TestHistorySortsByDateAndHidesOtherUsersOrders(t *testing.T) {
	s := newShop(t)
	user := s.signUp("buyer")
	first := placeOrder(user, buyNowPickup(cable, 1))
	second := placeOrder(user, buyNowPickup(mug, 1))
	foreign := placeOrder(s.signUp("other"), buyNowPickup(cable, 1))

	ids := func(orders []response.OrderSummary) []int {
		result := []int{}
		for _, o := range orders {
			result = append(result, o.ID)
		}

		return result
	}
	newest := ids(get[[]response.OrderSummary](user, "/api/Order/My"))
	oldest := ids(get[[]response.OrderSummary](user, "/api/Order/My?sort=old"))

	expectEqual(t, fmt.Sprint(newest), fmt.Sprint([]int{second.ID, first.ID}))
	expectEqual(t, fmt.Sprint(oldest), fmt.Sprint([]int{first.ID, second.ID}))
	expectStatus(t, user.status(http.MethodGet, fmt.Sprintf("/api/Order/My/%d", foreign.ID), nil), http.StatusNotFound)
}

func TestCancellingReturnsStockAndFreezesStatus(t *testing.T) {
	s := newShop(t)
	order := placeOrder(s.signUp("buyer"), buyNowPickup(speaker, 3))
	expectEqual(t, stockOf(s, speaker), 5)

	path := fmt.Sprintf("/api/Order/%d/Status", order.ID)
	canceled := send[response.Order](s.admin(), http.MethodPut, path, request.Status{Status: entity.StatusCancelled})
	expectEqual(t, canceled.Status, entity.StatusCancelled)
	expectEqual(t, stockOf(s, speaker), 8)
	expectStatus(t, s.admin().status(http.MethodPut, path, request.Status{Status: entity.StatusCancelled}), http.StatusBadRequest)
}
