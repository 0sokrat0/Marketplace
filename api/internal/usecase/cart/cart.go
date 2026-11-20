package cart

import (
	"context"
	"fmt"

	"github.com/0sokrat0/marketplace/internal/entity"
	"github.com/0sokrat0/marketplace/internal/repo"
	"github.com/0sokrat0/marketplace/internal/usecase"
)

type UseCase struct {
	repo    repo.CartRepo
	catalog repo.CatalogRepo
}

func New(r repo.CartRepo, c repo.CatalogRepo) usecase.Cart {
	return &UseCase{repo: r, catalog: c}
}

func (uc *UseCase) Get(ctx context.Context, userID int) (entity.Cart, error) {
	cart, err := uc.repo.Cart(ctx, userID)
	if err != nil {
		return entity.Cart{}, fmt.Errorf("CartUseCase - Get - uc.repo.Cart: %w", err)
	}

	return cart, nil
}

func (uc *UseCase) setChecked(ctx context.Context, userID, productID, quantity int) (entity.Cart, error) {
	product, err := uc.catalog.GetProduct(ctx, productID)
	if err != nil {
		return entity.Cart{}, fmt.Errorf("CartUseCase - setChecked - uc.catalog.GetProduct: %w", err)
	}

	if err := product.CheckPurchase(quantity); err != nil {
		return entity.Cart{}, fmt.Errorf("CartUseCase - setChecked - product.CheckPurchase: %w", err)
	}

	if err := uc.repo.SetQuantity(ctx, userID, productID, quantity); err != nil {
		return entity.Cart{}, fmt.Errorf("CartUseCase - setChecked - uc.repo.SetQuantity: %w", err)
	}

	return uc.Get(ctx, userID)
}

func (uc *UseCase) Add(ctx context.Context, userID, productID, quantity int) (entity.Cart, error) {
	if quantity < 1 {
		return entity.Cart{}, entity.ErrInvalidQuantity
	}

	have, err := uc.repo.Quantity(ctx, userID, productID)
	if err != nil {
		return entity.Cart{}, fmt.Errorf("CartUseCase - Add - uc.repo.Quantity: %w", err)
	}

	return uc.setChecked(ctx, userID, productID, have+quantity)
}

func (uc *UseCase) SetQuantity(ctx context.Context, userID, productID, quantity int) (entity.Cart, error) {
	if quantity < 1 {
		return entity.Cart{}, entity.ErrInvalidQuantity
	}

	have, err := uc.repo.Quantity(ctx, userID, productID)
	if err != nil {
		return entity.Cart{}, fmt.Errorf("CartUseCase - SetQuantity - uc.repo.Quantity: %w", err)
	}

	if have == 0 {
		return entity.Cart{}, entity.ErrNotInCart
	}

	return uc.setChecked(ctx, userID, productID, quantity)
}

func (uc *UseCase) Remove(ctx context.Context, userID, productID int) (entity.Cart, error) {
	if err := uc.repo.Remove(ctx, userID, productID); err != nil {
		return entity.Cart{}, fmt.Errorf("CartUseCase - Remove - uc.repo.Remove: %w", err)
	}

	return uc.Get(ctx, userID)
}

func (uc *UseCase) Favorites(ctx context.Context, userID int) ([]entity.Product, error) {
	ids, err := uc.repo.FavoriteIDs(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("CartUseCase - Favorites - uc.repo.FavoriteIDs: %w", err)
	}

	products, err := uc.catalog.ProductsByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("CartUseCase - Favorites - uc.catalog.ProductsByIDs: %w", err)
	}

	return products, nil
}

func (uc *UseCase) AddFavorite(ctx context.Context, userID, productID int) error {
	if _, err := uc.catalog.GetProduct(ctx, productID); err != nil {
		return fmt.Errorf("CartUseCase - AddFavorite - uc.catalog.GetProduct: %w", err)
	}

	if err := uc.repo.AddFavorite(ctx, userID, productID); err != nil {
		return fmt.Errorf("CartUseCase - AddFavorite - uc.repo.AddFavorite: %w", err)
	}

	return nil
}

func (uc *UseCase) RemoveFavorite(ctx context.Context, userID, productID int) error {
	if err := uc.repo.RemoveFavorite(ctx, userID, productID); err != nil {
		return fmt.Errorf("CartUseCase - RemoveFavorite - uc.repo.RemoveFavorite: %w", err)
	}

	return nil
}

func (uc *UseCase) FavoriteToCart(ctx context.Context, userID, productID int) (entity.Cart, error) {
	favorite, err := uc.repo.IsFavorite(ctx, userID, productID)
	if err != nil {
		return entity.Cart{}, fmt.Errorf("CartUseCase - FavoriteToCart - uc.repo.IsFavorite: %w", err)
	}

	if !favorite {
		return entity.Cart{}, entity.ErrNotInFavorites
	}

	cart, err := uc.Add(ctx, userID, productID, 1)
	if err != nil {
		return entity.Cart{}, fmt.Errorf("CartUseCase - FavoriteToCart - uc.Add: %w", err)
	}

	if err := uc.repo.RemoveFavorite(ctx, userID, productID); err != nil {
		return entity.Cart{}, fmt.Errorf("CartUseCase - FavoriteToCart - uc.repo.RemoveFavorite: %w", err)
	}

	return cart, nil
}
