package order

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/0sokrat0/marketplace/internal/entity"
	"github.com/0sokrat0/marketplace/internal/repo"
	"github.com/0sokrat0/marketplace/internal/usecase"
)

type UseCase struct {
	repo    repo.OrderRepo
	cart    repo.CartRepo
	catalog repo.CatalogRepo
}

func New(r repo.OrderRepo, cart repo.CartRepo, c repo.CatalogRepo) usecase.Order {
	return &UseCase{repo: r, cart: cart, catalog: c}
}

func (uc *UseCase) List(ctx context.Context, userID int, newestFirst bool) ([]entity.Order, error) {
	orders, err := uc.repo.List(ctx, userID, newestFirst)
	if err != nil {
		return nil, fmt.Errorf("OrderUseCase - List - uc.repo.List: %w", err)
	}

	return orders, nil
}

func (uc *UseCase) Get(ctx context.Context, id, userID int) (entity.Order, error) {
	order, err := uc.repo.Get(ctx, id, userID)
	if err != nil {
		return entity.Order{}, fmt.Errorf("OrderUseCase - Get - uc.repo.Get: %w", err)
	}

	return order, nil
}

func (uc *UseCase) items(ctx context.Context, userID int, buyNow *entity.OrderItem) ([]entity.OrderItem, error) {
	var items []entity.OrderItem

	if buyNow != nil {
		if buyNow.Quantity < 1 {
			return nil, entity.ErrInvalidQuantity
		}

		product, err := uc.catalog.GetProduct(ctx, buyNow.ProductID)
		if err != nil {
			return nil, fmt.Errorf("OrderUseCase - items - uc.catalog.GetProduct: %w", err)
		}

		if err := product.CheckPurchase(buyNow.Quantity); err != nil {
			return nil, fmt.Errorf("OrderUseCase - items - product.CheckPurchase: %w", err)
		}

		return append(items, entity.OrderItem{ProductID: product.ID, Name: product.Name, Quantity: buyNow.Quantity, UnitPrice: product.Price}), nil
	}

	cart, err := uc.cart.Cart(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("OrderUseCase - items - uc.cart.Cart: %w", err)
	}

	if len(cart.Items) == 0 {
		return nil, entity.ErrEmptyCart
	}

	for i := range cart.Items {
		item := &cart.Items[i]

		if err := item.Product.CheckPurchase(item.Quantity); err != nil {
			return nil, fmt.Errorf("OrderUseCase - items - product.CheckPurchase: %w", err)
		}

		items = append(items, entity.OrderItem{ProductID: item.Product.ID, Name: item.Product.Name, Quantity: item.Quantity, UnitPrice: item.Product.Price})
	}

	return items, nil
}

func (uc *UseCase) delivery(ctx context.Context, order *entity.Order, checkout entity.Checkout) error {
	if checkout.DeliveryMethod == entity.Delivery {
		address := strings.TrimSpace(checkout.Address)

		if order.Total() < entity.DeliveryThreshold {
			return entity.ErrDeliveryThreshold
		}

		if n := utf8.RuneCountInString(address); n < entity.MinAddressLen || n > entity.MaxAddressLen {
			return entity.ErrInvalidDelivery
		}

		order.Address = address

		return nil
	}

	if checkout.PickupPointID == nil {
		return entity.ErrPickupPointRequired
	}

	point, err := uc.catalog.GetPickupPoint(ctx, *checkout.PickupPointID)
	if errors.Is(err, entity.ErrPickupPointNotFound) {
		return entity.ErrPickupPointRequired
	}

	if err != nil {
		return fmt.Errorf("OrderUseCase - delivery - uc.catalog.GetPickupPoint: %w", err)
	}

	order.PickupPoint = &point

	return nil
}

func (uc *UseCase) Create(ctx context.Context, userID int, checkout entity.Checkout) (entity.Order, error) {
	if !slices.Contains(entity.DeliveryMethods(), checkout.DeliveryMethod) {
		return entity.Order{}, entity.ErrInvalidDeliveryMethod
	}

	items, err := uc.items(ctx, userID, checkout.BuyNow)
	if err != nil {
		return entity.Order{}, err
	}

	order := entity.Order{
		UserID:         userID,
		CreatedAt:      time.Now().UTC(),
		Status:         entity.StatusPlaced,
		DeliveryMethod: checkout.DeliveryMethod,
		Items:          items,
	}

	if err := uc.delivery(ctx, &order, checkout); err != nil {
		return entity.Order{}, err
	}

	if err := uc.repo.Store(ctx, &order, checkout.BuyNow == nil); err != nil {
		return entity.Order{}, fmt.Errorf("OrderUseCase - Create - uc.repo.Store: %w", err)
	}

	return uc.Get(ctx, order.ID, userID)
}

func (uc *UseCase) SetStatus(ctx context.Context, id int, status string) (entity.Order, error) {
	if !slices.Contains(entity.OrderStatuses(), status) {
		return entity.Order{}, entity.ErrInvalidStatus
	}

	current, err := uc.repo.Get(ctx, id, 0)
	if err != nil {
		return entity.Order{}, fmt.Errorf("OrderUseCase - SetStatus - uc.repo.Get: %w", err)
	}

	if current.Status == entity.StatusCancelled {
		return entity.Order{}, entity.ErrOrderCancelled
	}

	if err := uc.repo.UpdateStatus(ctx, id, status, status == entity.StatusCancelled); err != nil {
		return entity.Order{}, fmt.Errorf("OrderUseCase - SetStatus - uc.repo.UpdateStatus: %w", err)
	}

	return uc.Get(ctx, id, 0)
}
