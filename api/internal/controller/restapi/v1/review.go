package v1

import (
	"net/http"

	"github.com/0sokrat0/marketplace/internal/controller/restapi/v1/request"
	"github.com/0sokrat0/marketplace/internal/controller/restapi/v1/response"
)

func (r *V1) reviews(w http.ResponseWriter, req *http.Request) {
	reviews, err := r.r.List(req.Context(), pathID(req))
	if err != nil {
		r.fail(w, err, "restapi - v1 - reviews")

		return
	}

	r.respond(w, response.NewReviews(reviews))
}

func (r *V1) saveReview(w http.ResponseWriter, req *http.Request) {
	body, ok := bind[request.Review](r, w, req, "restapi - v1 - saveReview")
	if !ok {
		return
	}

	review, err := r.r.Save(req.Context(), userID(req), pathID(req), body.Rating, body.Text)
	if err != nil {
		r.fail(w, err, "restapi - v1 - saveReview")

		return
	}

	r.respond(w, response.NewReview(&review))
}

func (r *V1) deleteReview(w http.ResponseWriter, req *http.Request) {
	if err := r.r.Delete(req.Context(), pathID(req)); err != nil {
		r.fail(w, err, "restapi - v1 - deleteReview")

		return
	}

	w.WriteHeader(http.StatusNoContent)
}
