package entity

import "time"

const (
	MinRating     = 1
	MaxRating     = 5
	MaxReviewText = 1000
)

type Review struct {
	ID        int
	ProductID int
	UserLogin string
	Rating    int
	Text      string
	CreatedAt time.Time
}
