package v1

import (
	"net/http"

	"github.com/0sokrat0/marketplace/internal/controller/restapi/v1/request"
	"github.com/0sokrat0/marketplace/internal/controller/restapi/v1/response"
)

func (r *V1) cartGet(w http.ResponseWriter, req *http.Request) {
	cart, err := r.cart.Get(req.Context(), userID(req))
	if err != nil {
		r.fail(w, err, "restapi - v1 - cartGet")

		return
	}

	r.respond(w, response.NewCart(&cart))
}

func (r *V1) cartAdd(w http.ResponseWriter, req *http.Request) {
	body, ok := bind[request.AddToCart](r, w, req, "restapi - v1 - cartAdd")
	if !ok {
		return
	}

	cart, err := r.cart.Add(req.Context(), userID(req), body.ProductID, body.Quantity)
	if err != nil {
		r.fail(w, err, "restapi - v1 - cartAdd")

		return
	}

	r.respond(w, response.NewCart(&cart))
}

func (r *V1) cartSetQuantity(w http.ResponseWriter, req *http.Request) {
	body, ok := bind[request.Quantity](r, w, req, "restapi - v1 - cartSetQuantity")
	if !ok {
		return
	}

	cart, err := r.cart.SetQuantity(req.Context(), userID(req), pathID(req), body.Quantity)
	if err != nil {
		r.fail(w, err, "restapi - v1 - cartSetQuantity")

		return
	}

	r.respond(w, response.NewCart(&cart))
}

func (r *V1) cartRemove(w http.ResponseWriter, req *http.Request) {
	cart, err := r.cart.Remove(req.Context(), userID(req), pathID(req))
	if err != nil {
		r.fail(w, err, "restapi - v1 - cartRemove")

		return
	}

	r.respond(w, response.NewCart(&cart))
}

func (r *V1) favorites(w http.ResponseWriter, req *http.Request) {
	products, err := r.cart.Favorites(req.Context(), userID(req))
	if err != nil {
		r.fail(w, err, "restapi - v1 - favorites")

		return
	}

	r.respond(w, response.NewProducts(products))
}

func (r *V1) favoriteAdd(w http.ResponseWriter, req *http.Request) {
	if err := r.cart.AddFavorite(req.Context(), userID(req), pathID(req)); err != nil {
		r.fail(w, err, "restapi - v1 - favoriteAdd")

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (r *V1) favoriteRemove(w http.ResponseWriter, req *http.Request) {
	if err := r.cart.RemoveFavorite(req.Context(), userID(req), pathID(req)); err != nil {
		r.fail(w, err, "restapi - v1 - favoriteRemove")

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (r *V1) favoriteToCart(w http.ResponseWriter, req *http.Request) {
	cart, err := r.cart.FavoriteToCart(req.Context(), userID(req), pathID(req))
	if err != nil {
		r.fail(w, err, "restapi - v1 - favoriteToCart")

		return
	}

	r.respond(w, response.NewCart(&cart))
}
