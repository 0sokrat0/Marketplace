package entity

import "time"

const (
	Delivery = "Доставка"
	Pickup   = "Самовывоз"

	StatusPlaced    = "Оформлен"
	StatusCancelled = "Отменён"

	DeliveryThreshold = 600.0
	MinAddressLen     = 5
	MaxAddressLen     = 200
)

func DeliveryMethods() []string { return []string{Delivery, Pickup} }

func OrderStatuses() []string {
	return []string{StatusPlaced, "В обработке", "Передан в доставку", "Готов к выдаче", "Получен", StatusCancelled}
}

type OrderItem struct {
	ProductID int
	Name      string
	Quantity  int
	UnitPrice float64
}

type Order struct {
	ID             int
	UserID         int
	UserLogin      string
	CreatedAt      time.Time
	Status         string
	DeliveryMethod string
	Address        string
	PickupPoint    *PickupPoint
	Items          []OrderItem
}

type Checkout struct {
	DeliveryMethod string
	Address        string
	PickupPointID  *int
	BuyNow         *OrderItem
}

func (i *OrderItem) LineTotal() float64 { return Round2(i.UnitPrice * float64(i.Quantity)) }

func (o *Order) Total() float64 {
	total := 0.0
	for i := range o.Items {
		total += o.Items[i].LineTotal()
	}

	return Round2(total)
}

func (o *Order) Destination() string {
	if o.PickupPoint != nil {
		return o.PickupPoint.Name + ", " + o.PickupPoint.Address
	}

	return o.Address
}
