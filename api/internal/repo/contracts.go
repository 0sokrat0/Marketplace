package repo

import (
	"context"

	"github.com/0sokrat0/marketplace/internal/entity"
)

type (
	UserRepo interface {
		Store(ctx context.Context, user *entity.User) error
		GetByLogin(ctx context.Context, login string) (entity.User, error)
	}

	CatalogRepo interface {
		Categories(ctx context.Context) ([]entity.Category, error)
		CategoryExists(ctx context.Context, id int) (bool, error)
		CategoryNameTaken(ctx context.Context, name string, ownID int) (bool, error)
		StoreCategory(ctx context.Context, category *entity.Category) error

		PickupPoints(ctx context.Context) ([]entity.PickupPoint, error)
		GetPickupPoint(ctx context.Context, id int) (entity.PickupPoint, error)
		PickupPointUsed(ctx context.Context, id int) (bool, error)
		StorePickupPoint(ctx context.Context, point *entity.PickupPoint) error
		DeletePickupPoint(ctx context.Context, id int) error

		Products(ctx context.Context, filter entity.ProductFilter) ([]entity.Product, error)
		ProductsByIDs(ctx context.Context, ids []int) ([]entity.Product, error)
		GetProduct(ctx context.Context, id int) (entity.Product, error)
		StoreProduct(ctx context.Context, product *entity.Product) error
	}

	ReviewRepo interface {
		ByProduct(ctx context.Context, productID int) ([]entity.Review, error)
		Store(ctx context.Context, userID int, review *entity.Review) error
		Delete(ctx context.Context, id int) error
	}

	CartRepo interface {
		Cart(ctx context.Context, userID int) (entity.Cart, error)
		Quantity(ctx context.Context, userID, productID int) (int, error)
		SetQuantity(ctx context.Context, userID, productID, quantity int) error
		Remove(ctx context.Context, userID, productID int) error

		FavoriteIDs(ctx context.Context, userID int) ([]int, error)
		IsFavorite(ctx context.Context, userID, productID int) (bool, error)
		AddFavorite(ctx context.Context, userID, productID int) error
		RemoveFavorite(ctx context.Context, userID, productID int) error
	}

	OrderRepo interface {
		List(ctx context.Context, userID int, newestFirst bool) ([]entity.Order, error)
		Get(ctx context.Context, id, userID int) (entity.Order, error)
		Store(ctx context.Context, order *entity.Order, clearCart bool) error
		UpdateStatus(ctx context.Context, id int, status string, restock bool) error
	}
)
