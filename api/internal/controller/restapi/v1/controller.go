package v1

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/0sokrat0/marketplace/internal/controller/restapi/middleware"
	"github.com/0sokrat0/marketplace/internal/usecase"
	"github.com/0sokrat0/marketplace/pkg/logger"
	"github.com/go-playground/validator/v10"
)

type V1 struct {
	u    usecase.User
	c    usecase.Catalog
	r    usecase.Review
	cart usecase.Cart
	o    usecase.Order
	l    logger.Interface
	v    *validator.Validate
	errs []apiError
}

func bind[B any](r *V1, w http.ResponseWriter, req *http.Request, where string) (B, bool) {
	var body B

	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		r.l.Error(err, where)
		errorResponse(w, http.StatusBadRequest, _invalidBody)

		return body, false
	}

	if err := r.v.Struct(body); err != nil {
		r.l.Error(err, where)
		errorResponse(w, http.StatusBadRequest, _invalidBody)

		return body, false
	}

	return body, true
}

func (r *V1) respond(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(body); err != nil {
		r.l.Error(err, "restapi - v1 - respond")
	}
}

func userID(req *http.Request) int {
	return middleware.UserID(req.Context())
}

func pathID(req *http.Request) int {
	id, err := strconv.Atoi(req.PathValue("id"))
	if err != nil {
		return 0
	}

	return id
}
