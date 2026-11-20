package v1

import (
	"net/http"

	"github.com/0sokrat0/marketplace/internal/controller/restapi/v1/request"
	"github.com/0sokrat0/marketplace/internal/controller/restapi/v1/response"
	"github.com/0sokrat0/marketplace/internal/entity"
)

func (r *V1) orders(w http.ResponseWriter, req *http.Request) {
	orders, err := r.o.List(req.Context(), 0, true)
	if err != nil {
		r.fail(w, err, "restapi - v1 - orders")

		return
	}

	r.respond(w, response.NewOrderSummaries(orders))
}

func (r *V1) order(w http.ResponseWriter, req *http.Request) {
	order, err := r.o.Get(req.Context(), pathID(req), 0)
	if err != nil {
		r.fail(w, err, "restapi - v1 - order")

		return
	}

	r.respond(w, response.NewOrder(&order))
}

func (r *V1) myOrders(w http.ResponseWriter, req *http.Request) {
	orders, err := r.o.List(req.Context(), userID(req), req.URL.Query().Get("sort") != "old")
	if err != nil {
		r.fail(w, err, "restapi - v1 - myOrders")

		return
	}

	r.respond(w, response.NewOrderSummaries(orders))
}

func (r *V1) myOrder(w http.ResponseWriter, req *http.Request) {
	order, err := r.o.Get(req.Context(), pathID(req), userID(req))
	if err != nil {
		r.fail(w, err, "restapi - v1 - myOrder")

		return
	}

	r.respond(w, response.NewOrder(&order))
}

func (r *V1) createOrder(w http.ResponseWriter, req *http.Request) {
	body, ok := bind[request.CreateOrder](r, w, req, "restapi - v1 - createOrder")
	if !ok {
		return
	}

	checkout := entity.Checkout{DeliveryMethod: body.DeliveryMethod, Address: body.Address, PickupPointID: body.PickupPointID}
	if body.BuyNow != nil {
		checkout.BuyNow = &entity.OrderItem{ProductID: body.BuyNow.ProductID, Quantity: body.BuyNow.Quantity}
	}

	order, err := r.o.Create(req.Context(), userID(req), checkout)
	if err != nil {
		r.fail(w, err, "restapi - v1 - createOrder")

		return
	}

	r.respond(w, response.NewOrder(&order))
}

func (r *V1) setOrderStatus(w http.ResponseWriter, req *http.Request) {
	body, ok := bind[request.Status](r, w, req, "restapi - v1 - setOrderStatus")
	if !ok {
		return
	}

	order, err := r.o.SetStatus(req.Context(), pathID(req), body.Status)
	if err != nil {
		r.fail(w, err, "restapi - v1 - setOrderStatus")

		return
	}

	r.respond(w, response.NewOrder(&order))
}
