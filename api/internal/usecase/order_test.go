package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/0sokrat0/marketplace/internal/entity"
	"github.com/0sokrat0/marketplace/internal/usecase"
	"github.com/0sokrat0/marketplace/internal/usecase/order"
	"go.uber.org/mock/gomock"
)

type orderMocks struct {
	orders  *MockOrderRepo
	carts   *MockCartRepo
	catalog *MockCatalogRepo
}

func newOrder(t *testing.T) (usecase.Order, orderMocks) {
	t.Helper()

	ctrl := gomock.NewController(t)
	m := orderMocks{NewMockOrderRepo(ctrl), NewMockCartRepo(ctrl), NewMockCatalogRepo(ctrl)}

	return order.New(m.orders, m.carts, m.catalog), m
}

func buyNow(price float64, quantity int) *entity.OrderItem {
	return &entity.OrderItem{ProductID: 1, Quantity: quantity, UnitPrice: price}
}

func TestOrderCreateDeliveryRules(t *testing.T) {
	t.Parallel()

	point := 1

	tests := []struct {
		name     string
		price    float64
		checkout entity.Checkout
		want     error
	}{
		{"unknown method", 1000, entity.Checkout{DeliveryMethod: "Курьер"}, entity.ErrInvalidDeliveryMethod},
		{"delivery below threshold", 310, entity.Checkout{DeliveryMethod: entity.Delivery, Address: "Москва, Пушкина 1"}, entity.ErrDeliveryThreshold},
		{"delivery without address", 1250, entity.Checkout{DeliveryMethod: entity.Delivery, Address: " "}, entity.ErrInvalidDelivery},
		{"pickup without point", 310, entity.Checkout{DeliveryMethod: entity.Pickup}, entity.ErrPickupPointRequired},
		{"pickup with unknown point", 310, entity.Checkout{DeliveryMethod: entity.Pickup, PickupPointID: &point}, entity.ErrPickupPointRequired},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			uc, m := newOrder(t)

			tc.checkout.BuyNow = buyNow(tc.price, 1)

			if !errors.Is(tc.want, entity.ErrInvalidDeliveryMethod) {
				m.catalog.EXPECT().GetProduct(gomock.Any(), 1).Return(entity.Product{ID: 1, Price: tc.price, IsAvailable: true, Stock: 5}, nil)
			}

			if tc.name == "pickup with unknown point" {
				m.catalog.EXPECT().GetPickupPoint(gomock.Any(), 1).Return(entity.PickupPoint{}, entity.ErrPickupPointNotFound)
			}

			_, err := uc.Create(context.Background(), 1, tc.checkout)

			requireErr(t, err, tc.want)
		})
	}
}

func TestOrderCreateStockRules(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		quantity int
		product  entity.Product
		want     error
	}{
		{"zero quantity", 0, entity.Product{}, entity.ErrInvalidQuantity},
		{"withdrawn", 1, entity.Product{ID: 1, Stock: 5}, entity.ErrProductUnavailable},
		{"too many", 9, entity.Product{ID: 1, IsAvailable: true, Stock: 8}, entity.ErrNotEnoughStock},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			uc, m := newOrder(t)

			if tc.quantity > 0 {
				m.catalog.EXPECT().GetProduct(gomock.Any(), 1).Return(tc.product, nil)
			}

			_, err := uc.Create(context.Background(), 1, entity.Checkout{DeliveryMethod: entity.Pickup, BuyNow: buyNow(10, tc.quantity)})

			requireErr(t, err, tc.want)
		})
	}
}

func TestOrderCreateEmptyCart(t *testing.T) {
	t.Parallel()

	uc, m := newOrder(t)

	m.carts.EXPECT().Cart(gomock.Any(), 1).Return(entity.Cart{}, nil)

	_, err := uc.Create(context.Background(), 1, entity.Checkout{DeliveryMethod: entity.Pickup})

	requireErr(t, err, entity.ErrEmptyCart)
}

func TestOrderCreateFromCartClearsIt(t *testing.T) {
	t.Parallel()

	uc, m := newOrder(t)

	point := 1
	cart := entity.Cart{Items: []entity.CartItem{{Product: entity.Product{ID: 1, Name: "Кабель", Price: 310, IsAvailable: true, Stock: 5}, Quantity: 2}}}

	m.carts.EXPECT().Cart(gomock.Any(), 1).Return(cart, nil)
	m.catalog.EXPECT().GetPickupPoint(gomock.Any(), 1).Return(entity.PickupPoint{ID: 1}, nil)
	m.orders.EXPECT().Store(gomock.Any(), gomock.Any(), true).DoAndReturn(func(_ context.Context, o *entity.Order, _ bool) error {
		if o.Total() != 620 || o.Status != entity.StatusPlaced || o.UserID != 1 {
			t.Fatalf("unexpected order: %+v", o)
		}

		o.ID = 3

		return nil
	})
	m.orders.EXPECT().Get(gomock.Any(), 3, 1).Return(entity.Order{ID: 3}, nil)

	_, err := uc.Create(context.Background(), 1, entity.Checkout{DeliveryMethod: entity.Pickup, PickupPointID: &point})

	requireNoErr(t, err)
}

func TestOrderBuyNowKeepsCart(t *testing.T) {
	t.Parallel()

	uc, m := newOrder(t)

	point := 1

	m.catalog.EXPECT().GetProduct(gomock.Any(), 1).Return(entity.Product{ID: 1, Price: 310, IsAvailable: true, Stock: 5}, nil)
	m.catalog.EXPECT().GetPickupPoint(gomock.Any(), 1).Return(entity.PickupPoint{ID: 1}, nil)
	m.orders.EXPECT().Store(gomock.Any(), gomock.Any(), false).Return(nil)
	m.orders.EXPECT().Get(gomock.Any(), 0, 1).Return(entity.Order{}, nil)

	_, err := uc.Create(context.Background(), 1, entity.Checkout{DeliveryMethod: entity.Pickup, PickupPointID: &point, BuyNow: buyNow(0, 1)})

	requireNoErr(t, err)
}

func TestOrderSetStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		status  string
		current string
		restock bool
		want    error
	}{
		{"unknown status", "Потерян", "", false, entity.ErrInvalidStatus},
		{"canceled order is frozen", "Получен", entity.StatusCancelled, false, entity.ErrOrderCancelled},
		{"cancel returns stock", entity.StatusCancelled, entity.StatusPlaced, true, nil},
		{"ordinary change keeps stock", "Получен", entity.StatusPlaced, false, nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			uc, m := newOrder(t)

			if tc.current != "" {
				m.orders.EXPECT().Get(gomock.Any(), 1, 0).Return(entity.Order{ID: 1, Status: tc.current}, nil).AnyTimes()
			}

			if tc.want == nil {
				m.orders.EXPECT().UpdateStatus(gomock.Any(), 1, tc.status, tc.restock).Return(nil)
			}

			_, err := uc.SetStatus(context.Background(), 1, tc.status)

			if tc.want == nil {
				requireNoErr(t, err)

				return
			}

			requireErr(t, err, tc.want)
		})
	}
}
