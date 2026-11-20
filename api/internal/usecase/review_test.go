package usecase_test

import (
	"context"
	"strings"
	"testing"

	"github.com/0sokrat0/marketplace/internal/entity"
	"github.com/0sokrat0/marketplace/internal/usecase"
	"github.com/0sokrat0/marketplace/internal/usecase/review"
	"go.uber.org/mock/gomock"
)

func newReview(t *testing.T) (usecase.Review, *MockReviewRepo, *MockCatalogRepo) {
	t.Helper()

	ctrl := gomock.NewController(t)
	reviews, catalog := NewMockReviewRepo(ctrl), NewMockCatalogRepo(ctrl)

	return review.New(reviews, catalog), reviews, catalog
}

func TestReviewSaveRejectsBadInput(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		rating int
		text   string
		want   error
	}{
		{"rating below range", 0, "", entity.ErrInvalidRating},
		{"rating above range", 6, "", entity.ErrInvalidRating},
		{"text too long", 5, strings.Repeat("я", entity.MaxReviewText+1), entity.ErrReviewTooLong},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			uc, _, _ := newReview(t)

			_, err := uc.Save(context.Background(), 1, 1, tc.rating, tc.text)

			requireErr(t, err, tc.want)
		})
	}
}

func TestReviewSaveUnknownProduct(t *testing.T) {
	t.Parallel()

	uc, _, catalog := newReview(t)

	catalog.EXPECT().GetProduct(gomock.Any(), 9).Return(entity.Product{}, entity.ErrProductNotFound)

	_, err := uc.Save(context.Background(), 1, 9, 5, "")

	requireErr(t, err, entity.ErrProductNotFound)
}

func TestReviewSaveStoresTrimmedText(t *testing.T) {
	t.Parallel()

	uc, reviews, catalog := newReview(t)

	catalog.EXPECT().GetProduct(gomock.Any(), 9).Return(entity.Product{ID: 9}, nil)
	reviews.EXPECT().Store(gomock.Any(), 1, gomock.Any()).DoAndReturn(func(_ context.Context, _ int, r *entity.Review) error {
		if r.Text != "хорошо" || r.ProductID != 9 || r.CreatedAt.IsZero() {
			t.Fatalf("unexpected review: %+v", r)
		}

		return nil
	})

	_, err := uc.Save(context.Background(), 1, 9, 5, "  хорошо ")

	requireNoErr(t, err)
}

func TestReviewListUnknownProduct(t *testing.T) {
	t.Parallel()

	uc, _, catalog := newReview(t)

	catalog.EXPECT().GetProduct(gomock.Any(), 9).Return(entity.Product{}, entity.ErrProductNotFound)

	_, err := uc.List(context.Background(), 9)

	requireErr(t, err, entity.ErrProductNotFound)
}
