package usecase

import (
	"context"

	"github.com/0sokrat0/marketplace/internal/entity"
)

type (
	User interface {
		Register(ctx context.Context, login, password, repeat string) (entity.Session, error)
		Login(ctx context.Context, login, password string) (entity.Session, error)
	}

	Catalog interface {
		Categories(ctx context.Context) ([]entity.Category, error)
		SaveCategory(ctx context.Context, category entity.Category) (entity.Category, error)
		PickupPoints(ctx context.Context) ([]entity.PickupPoint, error)
		SavePickupPoint(ctx context.Context, point entity.PickupPoint) (entity.PickupPoint, error)
		DeletePickupPoint(ctx context.Context, id int) error
		Products(ctx context.Context, filter entity.ProductFilter) ([]entity.Product, error)
		Product(ctx context.Context, id int) (entity.Product, error)
		SaveProduct(ctx context.Context, product *entity.Product) (entity.Product, error)
	}

	Review interface {
		List(ctx context.Context, productID int) ([]entity.Review, error)
		Save(ctx context.Context, userID, productID, rating int, text string) (entity.Review, error)
		Delete(ctx context.Context, id int) error
	}

	Cart interface {
		Get(ctx context.Context, userID int) (entity.Cart, error)
		Add(ctx context.Context, userID, productID, quantity int) (entity.Cart, error)
		SetQuantity(ctx context.Context, userID, productID, quantity int) (entity.Cart, error)
		Remove(ctx context.Context, userID, productID int) (entity.Cart, error)
		Favorites(ctx context.Context, userID int) ([]entity.Product, error)
		AddFavorite(ctx context.Context, userID, productID int) error
		RemoveFavorite(ctx context.Context, userID, productID int) error
		FavoriteToCart(ctx context.Context, userID, productID int) (entity.Cart, error)
	}

	Order interface {
		List(ctx context.Context, userID int, newestFirst bool) ([]entity.Order, error)
		Get(ctx context.Context, id, userID int) (entity.Order, error)
		Create(ctx context.Context, userID int, checkout entity.Checkout) (entity.Order, error)
		SetStatus(ctx context.Context, id int, status string) (entity.Order, error)
	}
)
