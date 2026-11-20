package integration_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/0sokrat0/marketplace/internal/controller/restapi/v1/request"
	"github.com/0sokrat0/marketplace/internal/controller/restapi/v1/response"
)

func toCart(productID, quantity int) request.AddToCart {
	return request.AddToCart{ProductID: productID, Quantity: quantity}
}

func TestUnavailableProductCannotBeAdded(t *testing.T) {
	s := newShop(t)

	user := s.signUp("buyer")
	for _, id := range []int{outOfStock, withdrawn} {
		expectStatus(t, user.status(http.MethodPost, "/api/Cart/Items", toCart(id, 1)), http.StatusBadRequest)
	}

	expectStatus(t, user.status(http.MethodPost, "/api/Cart/Items", toCart(999, 1)), http.StatusNotFound)
	expectStatus(t, user.status(http.MethodPost, "/api/Cart/Items", toCart(cable, 0)), http.StatusBadRequest)
}

func TestQuantityCannotExceedStock(t *testing.T) {
	s := newShop(t)
	user := s.signUp("buyer")
	expectStatus(t, user.status(http.MethodPost, "/api/Cart/Items", toCart(speaker, 9)), http.StatusBadRequest)
}

func TestAddChangeAndRemoveKeepTotalsConsistent(t *testing.T) {
	s := newShop(t)
	user := s.signUp("buyer")
	send[response.Cart](user, http.MethodPost, "/api/Cart/Items", toCart(cable, 2))
	afterAdd := send[response.Cart](user, http.MethodPost, "/api/Cart/Items", toCart(mug, 1))
	expectEqual(t, afterAdd.Total, 2*310.0+350)

	afterChange := send[response.Cart](user, http.MethodPut, fmt.Sprintf("/api/Cart/Items/%d", cable), request.Quantity{Quantity: 3})
	expectEqual(t, afterChange.Total, 3*310.0+350)

	afterRemove := send[response.Cart](user, http.MethodDelete, fmt.Sprintf("/api/Cart/Items/%d", mug), nil)
	expectEqual(t, len(afterRemove.Items), 1)
	expectEqual(t, afterRemove.Total, 3*310.0)
}

func TestQuantityChangeRules(t *testing.T) {
	s := newShop(t)
	user := s.signUp("buyer")
	expectStatus(t, user.status(http.MethodPut, fmt.Sprintf("/api/Cart/Items/%d", cable), request.Quantity{Quantity: 1}), http.StatusNotFound)
	send[response.Cart](user, http.MethodPost, "/api/Cart/Items", toCart(cable, 1))
	expectStatus(t, user.status(http.MethodPut, fmt.Sprintf("/api/Cart/Items/%d", cable), request.Quantity{Quantity: 0}), http.StatusBadRequest)
	expectStatus(t, user.status(http.MethodPut, fmt.Sprintf("/api/Cart/Items/%d", cable), request.Quantity{Quantity: 101}), http.StatusBadRequest)
}

func TestFavoritesCanBeMovedToCart(t *testing.T) {
	s := newShop(t)
	user := s.signUp("buyer")
	path := fmt.Sprintf("/api/Favorite/%d", cable)
	expectStatus(t, user.status(http.MethodPost, path, nil), http.StatusNoContent)
	expectEqual(t, len(get[[]response.Product](user, "/api/Favorite")), 1)

	cart := send[response.Cart](user, http.MethodPost, path+"/ToCart", nil)
	expectEqual(t, len(cart.Items), 1)
	expectEqual(t, len(get[[]response.Product](user, "/api/Favorite")), 0)
	expectStatus(t, user.status(http.MethodPost, path+"/ToCart", nil), http.StatusNotFound)
}

func TestFavoriteCanBeRemoved(t *testing.T) {
	s := newShop(t)
	user := s.signUp("buyer")
	path := fmt.Sprintf("/api/Favorite/%d", mug)
	user.status(http.MethodPost, path, nil)
	expectStatus(t, user.status(http.MethodDelete, path, nil), http.StatusNoContent)
	expectEqual(t, len(get[[]response.Product](user, "/api/Favorite")), 0)
	expectStatus(t, user.status(http.MethodPost, "/api/Favorite/999", nil), http.StatusNotFound)
}

func TestCartIsPrivateToEachUser(t *testing.T) {
	s := newShop(t)
	send[response.Cart](s.signUp("first"), http.MethodPost, "/api/Cart/Items", toCart(cable, 1))
	expectEqual(t, len(get[response.Cart](s.signUp("second"), "/api/Cart").Items), 0)
}
