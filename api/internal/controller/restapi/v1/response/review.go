package response

import (
	"time"

	"github.com/0sokrat0/marketplace/internal/entity"
)

type Review struct {
	ID        int       `json:"id"`
	ProductID int       `json:"productId"`
	UserLogin string    `json:"userLogin"`
	Rating    int       `json:"rating"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"createdAt"`
}

func NewReview(r *entity.Review) Review {
	return Review{ID: r.ID, ProductID: r.ProductID, UserLogin: r.UserLogin, Rating: r.Rating, Text: r.Text, CreatedAt: r.CreatedAt}
}

func NewReviews(reviews []entity.Review) []Review {
	return mapSlice(reviews, NewReview)
}
