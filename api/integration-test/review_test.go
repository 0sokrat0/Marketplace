package integration_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/0sokrat0/marketplace/internal/controller/restapi/v1/request"
	"github.com/0sokrat0/marketplace/internal/controller/restapi/v1/response"
)

func reviewPath(productID int) string { return fmt.Sprintf("/api/Review/Product/%d", productID) }

func rate(c *client, rating int) response.Review {
	return send[response.Review](c, http.MethodPost, reviewPath(mug), request.Review{Rating: rating, Text: "текст"})
}

func TestAverageRatingIsCalculatedFromAllUsers(t *testing.T) {
	s := newShop(t)
	rate(s.signUp("first"), 5)
	rate(s.signUp("second"), 2)
	product := get[response.Product](s.guest(), fmt.Sprintf("/api/Product/%d", mug))
	expectEqual(t, product.AverageRating, 3.5)
	expectEqual(t, product.ReviewCount, 2)
}

func TestSecondReviewFromSameUserReplacesTheFirst(t *testing.T) {
	s := newShop(t)
	user := s.signUp("buyer")
	rate(user, 5)
	rate(user, 1)

	reviews := get[[]response.Review](s.guest(), reviewPath(mug))
	expectEqual(t, len(reviews), 1)
	expectEqual(t, reviews[0].Rating, 1)
	expectEqual(t, reviews[0].UserLogin, "buyer")
}

func TestGuestCannotWriteReview(t *testing.T) {
	s := newShop(t)
	body := request.Review{Rating: 5}
	expectStatus(t, s.guest().status(http.MethodPost, reviewPath(mug), body), http.StatusUnauthorized)
}

func TestReviewRejections(t *testing.T) {
	s := newShop(t)
	user := s.signUp("buyer")

	for _, rating := range []int{0, 6} {
		body := request.Review{Rating: rating}
		expectStatus(t, user.status(http.MethodPost, reviewPath(mug), body), http.StatusBadRequest)
	}

	expectStatus(t, user.status(http.MethodPost, reviewPath(999), request.Review{Rating: 5}), http.StatusNotFound)
	expectStatus(t, s.guest().status(http.MethodGet, reviewPath(999), nil), http.StatusNotFound)
}
