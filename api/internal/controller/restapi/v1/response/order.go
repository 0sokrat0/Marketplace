package response

import (
	"time"

	"github.com/0sokrat0/marketplace/internal/entity"
)

type OrderItem struct {
	ProductID int     `json:"productId"`
	Name      string  `json:"name"`
	Quantity  int     `json:"quantity"`
	UnitPrice float64 `json:"unitPrice"`
	LineTotal float64 `json:"lineTotal"`
}

type OrderSummary struct {
	ID             int       `json:"id"`
	CreatedAt      time.Time `json:"createdAt"`
	Status         string    `json:"status"`
	DeliveryMethod string    `json:"deliveryMethod"`
	Destination    string    `json:"destination"`
	Total          float64   `json:"total"`
	UserLogin      string    `json:"userLogin"`
}

type Order struct {
	OrderSummary
	Items []OrderItem `json:"items"`
}

func NewOrderSummary(o *entity.Order) OrderSummary {
	return OrderSummary{
		ID:             o.ID,
		CreatedAt:      o.CreatedAt,
		Status:         o.Status,
		DeliveryMethod: o.DeliveryMethod,
		Destination:    o.Destination(),
		Total:          o.Total(),
		UserLogin:      o.UserLogin,
	}
}

func NewOrderSummaries(orders []entity.Order) []OrderSummary {
	return mapSlice(orders, NewOrderSummary)
}

func NewOrder(o *entity.Order) Order {
	items := mapSlice(o.Items, func(i *entity.OrderItem) OrderItem {
		return OrderItem{ProductID: i.ProductID, Name: i.Name, Quantity: i.Quantity, UnitPrice: i.UnitPrice, LineTotal: i.LineTotal()}
	})

	return Order{OrderSummary: NewOrderSummary(o), Items: items}
}
