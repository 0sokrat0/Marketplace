package integration_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"github.com/0sokrat0/marketplace/internal/controller/restapi/v1/response"
)

func TestGuestCanBrowseCatalogAndReadReviews(t *testing.T) {
	s := newShop(t)
	products := get[[]response.Product](s.guest(), "/api/Product")
	expectEqual(t, len(products), 13)
	get[[]response.Review](s.guest(), fmt.Sprintf("/api/Review/Product/%d", mug))
	get[[]response.Category](s.guest(), "/api/Category")
	get[[]response.PickupPoint](s.guest(), "/api/PickupPoint")
}

func TestGuestCannotUseCartFavoritesOrOrders(t *testing.T) {
	s := newShop(t)
	for _, path := range []string{"/api/Cart", "/api/Favorite", "/api/Order/My"} {
		expectStatus(t, s.guest().status(http.MethodGet, path, nil), http.StatusUnauthorized)
	}
}

func TestUnknownProductIsNotFound(t *testing.T) {
	s := newShop(t)
	expectStatus(t, s.guest().status(http.MethodGet, "/api/Product/999", nil), http.StatusNotFound)
}

func TestSearchIgnoresCaseForCyrillic(t *testing.T) {
	s := newShop(t)
	found := get[[]response.Product](s.guest(), "/api/Product?search="+url.QueryEscape("КРУЖКА"))
	expectEqual(t, len(found), 1)
	expectEqual(t, found[0].Name, "Кружка керамическая")
}

func TestFilterByCategoryAndPrice(t *testing.T) {
	s := newShop(t)
	byCategory := get[[]response.Product](s.guest(), fmt.Sprintf("/api/Product?categoryId=%d", electronics))
	expectEqual(t, len(byCategory), 3)

	for _, p := range byCategory {
		expectEqual(t, p.CategoryID, electronics)
	}

	byPrice := get[[]response.Product](s.guest(), "/api/Product?minPrice=500&maxPrice=1000")
	expectEqual(t, len(byPrice), 3)

	for _, p := range byPrice {
		if p.Price < 500 || p.Price > 1000 {
			t.Fatalf("цена %v вне диапазона", p.Price)
		}
	}
}

func TestProductExposesPackSizeAndAvailability(t *testing.T) {
	s := newShop(t)
	product := func(id int) response.Product {
		return get[response.Product](s.guest(), fmt.Sprintf("/api/Product/%d", id))
	}
	expectEqual(t, *product(pens).PackSize, 10)
	expectEqual(t, product(pens).CanBuy, true)
	expectEqual(t, product(outOfStock).CanBuy, false)
	expectEqual(t, product(withdrawn).CanBuy, false)
	expectEqual(t, product(withdrawn).IsAvailable, false)
}
