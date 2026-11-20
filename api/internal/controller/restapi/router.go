package restapi

import (
	"net/http"

	"github.com/0sokrat0/marketplace/internal/controller/restapi/middleware"
	v1 "github.com/0sokrat0/marketplace/internal/controller/restapi/v1"
	"github.com/0sokrat0/marketplace/internal/usecase"
	"github.com/0sokrat0/marketplace/pkg/jwt"
	"github.com/0sokrat0/marketplace/pkg/logger"
)

func NewRouter(
	u usecase.User, c usecase.Catalog, rv usecase.Review, cart usecase.Cart, o usecase.Order,
	jwtManager *jwt.Manager, l logger.Interface,
) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	v1.NewRoutes(mux, u, c, rv, cart, o, jwtManager, l)

	return middleware.Recovery(l)(middleware.Logger(l)(mux))
}
