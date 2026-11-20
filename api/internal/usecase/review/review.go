package review

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/0sokrat0/marketplace/internal/entity"
	"github.com/0sokrat0/marketplace/internal/repo"
	"github.com/0sokrat0/marketplace/internal/usecase"
)

type UseCase struct {
	repo    repo.ReviewRepo
	catalog repo.CatalogRepo
}

func New(r repo.ReviewRepo, c repo.CatalogRepo) usecase.Review {
	return &UseCase{repo: r, catalog: c}
}

func (uc *UseCase) List(ctx context.Context, productID int) ([]entity.Review, error) {
	if _, err := uc.catalog.GetProduct(ctx, productID); err != nil {
		return nil, fmt.Errorf("ReviewUseCase - List - uc.catalog.GetProduct: %w", err)
	}

	reviews, err := uc.repo.ByProduct(ctx, productID)
	if err != nil {
		return nil, fmt.Errorf("ReviewUseCase - List - uc.repo.ByProduct: %w", err)
	}

	return reviews, nil
}

func (uc *UseCase) Save(ctx context.Context, userID, productID, rating int, text string) (entity.Review, error) {
	text = strings.TrimSpace(text)

	if rating < entity.MinRating || rating > entity.MaxRating {
		return entity.Review{}, entity.ErrInvalidRating
	}

	if utf8.RuneCountInString(text) > entity.MaxReviewText {
		return entity.Review{}, entity.ErrReviewTooLong
	}

	if _, err := uc.catalog.GetProduct(ctx, productID); err != nil {
		return entity.Review{}, fmt.Errorf("ReviewUseCase - Save - uc.catalog.GetProduct: %w", err)
	}

	review := entity.Review{ProductID: productID, Rating: rating, Text: text, CreatedAt: time.Now().UTC()}

	if err := uc.repo.Store(ctx, userID, &review); err != nil {
		return entity.Review{}, fmt.Errorf("ReviewUseCase - Save - uc.repo.Store: %w", err)
	}

	return review, nil
}

func (uc *UseCase) Delete(ctx context.Context, id int) error {
	if err := uc.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("ReviewUseCase - Delete - uc.repo.Delete: %w", err)
	}

	return nil
}
