package v1

import (
	"net/http"

	"github.com/0sokrat0/marketplace/internal/controller/restapi/middleware"
	"github.com/0sokrat0/marketplace/internal/entity"
	"github.com/0sokrat0/marketplace/internal/usecase"
	"github.com/0sokrat0/marketplace/pkg/jwt"
	"github.com/0sokrat0/marketplace/pkg/logger"
	"github.com/go-playground/validator/v10"
)

func newID(*http.Request) int { return 0 }

func NewRoutes(
	mux *http.ServeMux,
	u usecase.User, c usecase.Catalog, rv usecase.Review, cart usecase.Cart, o usecase.Order,
	jwtManager *jwt.Manager, l logger.Interface,
) {
	r := &V1{u: u, c: c, r: rv, cart: cart, o: o, l: l, v: validator.New(validator.WithRequiredStructEnabled()), errs: newErrors()}

	user := middleware.Auth(jwtManager)
	admin := middleware.Auth(jwtManager, entity.RoleAdmin)

	mux.HandleFunc("POST /api/Auth/Register", r.register)
	mux.HandleFunc("POST /api/Auth/Login", r.login)

	mux.HandleFunc("GET /api/Category", r.categories)
	mux.HandleFunc("POST /api/Category", admin(r.saveCategory(newID)))
	mux.HandleFunc("PUT /api/Category/{id}", admin(r.saveCategory(pathID)))

	mux.HandleFunc("GET /api/PickupPoint", r.pickupPoints)
	mux.HandleFunc("POST /api/PickupPoint", admin(r.savePickupPoint(newID)))
	mux.HandleFunc("PUT /api/PickupPoint/{id}", admin(r.savePickupPoint(pathID)))
	mux.HandleFunc("DELETE /api/PickupPoint/{id}", admin(r.deletePickupPoint))

	mux.HandleFunc("GET /api/Product", r.products)
	mux.HandleFunc("GET /api/Product/{id}", r.product)
	mux.HandleFunc("POST /api/Product", admin(r.saveProduct(newID)))
	mux.HandleFunc("PUT /api/Product/{id}", admin(r.saveProduct(pathID)))

	mux.HandleFunc("GET /api/Review/Product/{id}", r.reviews)
	mux.HandleFunc("POST /api/Review/Product/{id}", user(r.saveReview))
	mux.HandleFunc("DELETE /api/Review/{id}", admin(r.deleteReview))

	mux.HandleFunc("GET /api/Cart", user(r.cartGet))
	mux.HandleFunc("POST /api/Cart/Items", user(r.cartAdd))
	mux.HandleFunc("PUT /api/Cart/Items/{id}", user(r.cartSetQuantity))
	mux.HandleFunc("DELETE /api/Cart/Items/{id}", user(r.cartRemove))

	mux.HandleFunc("GET /api/Favorite", user(r.favorites))
	mux.HandleFunc("POST /api/Favorite/{id}", user(r.favoriteAdd))
	mux.HandleFunc("DELETE /api/Favorite/{id}", user(r.favoriteRemove))
	mux.HandleFunc("POST /api/Favorite/{id}/ToCart", user(r.favoriteToCart))

	mux.HandleFunc("GET /api/Order", admin(r.orders))
	mux.HandleFunc("GET /api/Order/{id}", admin(r.order))
	mux.HandleFunc("GET /api/Order/My", user(r.myOrders))
	mux.HandleFunc("GET /api/Order/My/{id}", user(r.myOrder))
	mux.HandleFunc("POST /api/Order", user(r.createOrder))
	mux.HandleFunc("PUT /api/Order/{id}/Status", admin(r.setOrderStatus))
}
