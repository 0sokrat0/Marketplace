package v1

import (
	"net/http"
	"strconv"

	"github.com/0sokrat0/marketplace/internal/controller/restapi/v1/request"
	"github.com/0sokrat0/marketplace/internal/controller/restapi/v1/response"
	"github.com/0sokrat0/marketplace/internal/entity"
)

func (r *V1) categories(w http.ResponseWriter, req *http.Request) {
	categories, err := r.c.Categories(req.Context())
	if err != nil {
		r.fail(w, err, "restapi - v1 - categories")

		return
	}

	r.respond(w, response.NewCategories(categories))
}

func (r *V1) saveCategory(id func(*http.Request) int) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		body, ok := bind[request.Category](r, w, req, "restapi - v1 - saveCategory")
		if !ok {
			return
		}

		category, err := r.c.SaveCategory(req.Context(), entity.Category{ID: id(req), Name: body.Name})
		if err != nil {
			r.fail(w, err, "restapi - v1 - saveCategory")

			return
		}

		r.respond(w, response.NewCategory(&category))
	}
}

func (r *V1) pickupPoints(w http.ResponseWriter, req *http.Request) {
	points, err := r.c.PickupPoints(req.Context())
	if err != nil {
		r.fail(w, err, "restapi - v1 - pickupPoints")

		return
	}

	r.respond(w, response.NewPickupPoints(points))
}

func (r *V1) savePickupPoint(id func(*http.Request) int) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		body, ok := bind[request.PickupPoint](r, w, req, "restapi - v1 - savePickupPoint")
		if !ok {
			return
		}

		point, err := r.c.SavePickupPoint(req.Context(), entity.PickupPoint{ID: id(req), Name: body.Name, Address: body.Address})
		if err != nil {
			r.fail(w, err, "restapi - v1 - savePickupPoint")

			return
		}

		r.respond(w, response.NewPickupPoint(&point))
	}
}

func (r *V1) deletePickupPoint(w http.ResponseWriter, req *http.Request) {
	if err := r.c.DeletePickupPoint(req.Context(), pathID(req)); err != nil {
		r.fail(w, err, "restapi - v1 - deletePickupPoint")

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (r *V1) products(w http.ResponseWriter, req *http.Request) {
	query := req.URL.Query()
	filter := entity.ProductFilter{Search: query.Get("search")}

	if id, err := strconv.Atoi(query.Get("categoryId")); err == nil {
		filter.CategoryID = id
	}

	if v, err := strconv.ParseFloat(query.Get("minPrice"), 64); err == nil {
		filter.MinPrice = &v
	}

	if v, err := strconv.ParseFloat(query.Get("maxPrice"), 64); err == nil {
		filter.MaxPrice = &v
	}

	products, err := r.c.Products(req.Context(), filter)
	if err != nil {
		r.fail(w, err, "restapi - v1 - products")

		return
	}

	r.respond(w, response.NewProducts(products))
}

func (r *V1) product(w http.ResponseWriter, req *http.Request) {
	product, err := r.c.Product(req.Context(), pathID(req))
	if err != nil {
		r.fail(w, err, "restapi - v1 - product")

		return
	}

	r.respond(w, response.NewProduct(&product))
}

func (r *V1) saveProduct(id func(*http.Request) int) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		body, ok := bind[request.Product](r, w, req, "restapi - v1 - saveProduct")
		if !ok {
			return
		}

		product, err := r.c.SaveProduct(req.Context(), &entity.Product{
			ID:            id(req),
			Name:          body.Name,
			Description:   body.Description,
			Price:         body.Price,
			ImageFileName: body.ImageFileName,
			CategoryID:    body.CategoryID,
			Stock:         body.Stock,
			PackSize:      body.PackSize,
			IsAvailable:   body.IsAvailable,
		})
		if err != nil {
			r.fail(w, err, "restapi - v1 - saveProduct")

			return
		}

		r.respond(w, response.NewProduct(&product))
	}
}
