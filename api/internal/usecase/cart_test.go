package usecase_test

import (
	"context"
	"testing"

	"github.com/0sokrat0/marketplace/internal/entity"
	"github.com/0sokrat0/marketplace/internal/usecase"
	"github.com/0sokrat0/marketplace/internal/usecase/cart"
	"go.uber.org/mock/gomock"
)

func newCart(t *testing.T) (usecase.Cart, *MockCartRepo, *MockCatalogRepo) {
	t.Helper()

	ctrl := gomock.NewController(t)
	carts, catalog := NewMockCartRepo(ctrl), NewMockCatalogRepo(ctrl)

	return cart.New(carts, catalog), carts, catalog
}

func TestCartAddRules(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		quantity int
		product  entity.Product
		want     error
	}{
		{"zero quantity", 0, entity.Product{}, entity.ErrInvalidQuantity},
		{"withdrawn product", 1, entity.Product{ID: 1, Stock: 5}, entity.ErrProductUnavailable},
		{"out of stock", 1, entity.Product{ID: 1, IsAvailable: true}, entity.ErrProductUnavailable},
		{"more than in stock", 3, entity.Product{ID: 1, IsAvailable: true, Stock: 2}, entity.ErrNotEnoughStock},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			uc, carts, catalog := newCart(t)

			if tc.quantity > 0 {
				carts.EXPECT().Quantity(gomock.Any(), 1, 1).Return(0, nil)
				catalog.EXPECT().GetProduct(gomock.Any(), 1).Return(tc.product, nil)
			}

			_, err := uc.Add(context.Background(), 1, 1, tc.quantity)

			requireErr(t, err, tc.want)
		})
	}
}

func TestCartAddKeepsEarlierQuantity(t *testing.T) {
	t.Parallel()

	uc, carts, catalog := newCart(t)

	carts.EXPECT().Quantity(gomock.Any(), 1, 1).Return(2, nil)
	catalog.EXPECT().GetProduct(gomock.Any(), 1).Return(entity.Product{ID: 1, IsAvailable: true, Stock: 10}, nil)
	carts.EXPECT().SetQuantity(gomock.Any(), 1, 1, 5).Return(nil)
	carts.EXPECT().Cart(gomock.Any(), 1).Return(entity.Cart{}, nil)

	_, err := uc.Add(context.Background(), 1, 1, 3)

	requireNoErr(t, err)
}

func TestCartSetQuantityNeedsProductInCart(t *testing.T) {
	t.Parallel()

	uc, carts, _ := newCart(t)

	carts.EXPECT().Quantity(gomock.Any(), 1, 1).Return(0, nil)

	_, err := uc.SetQuantity(context.Background(), 1, 1, 2)

	requireErr(t, err, entity.ErrNotInCart)
}

func TestCartFavoriteToCart(t *testing.T) {
	t.Parallel()

	t.Run("not a favorite", func(t *testing.T) {
		t.Parallel()

		uc, carts, _ := newCart(t)

		carts.EXPECT().IsFavorite(gomock.Any(), 1, 1).Return(false, nil)

		_, err := uc.FavoriteToCart(context.Background(), 1, 1)

		requireErr(t, err, entity.ErrNotInFavorites)
	})

	t.Run("moves one piece", func(t *testing.T) {
		t.Parallel()

		uc, carts, catalog := newCart(t)

		carts.EXPECT().IsFavorite(gomock.Any(), 1, 1).Return(true, nil)
		carts.EXPECT().Quantity(gomock.Any(), 1, 1).Return(0, nil)
		catalog.EXPECT().GetProduct(gomock.Any(), 1).Return(entity.Product{ID: 1, IsAvailable: true, Stock: 3}, nil)
		carts.EXPECT().SetQuantity(gomock.Any(), 1, 1, 1).Return(nil)
		carts.EXPECT().Cart(gomock.Any(), 1).Return(entity.Cart{}, nil)
		carts.EXPECT().RemoveFavorite(gomock.Any(), 1, 1).Return(nil)

		_, err := uc.FavoriteToCart(context.Background(), 1, 1)

		requireNoErr(t, err)
	})
}
