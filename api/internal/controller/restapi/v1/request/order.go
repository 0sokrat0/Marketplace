package request

type OrderItem struct {
	ProductID int `json:"productId" validate:"required"`
	Quantity  int `json:"quantity"  validate:"required,min=1"`
}

type CreateOrder struct {
	DeliveryMethod string     `json:"deliveryMethod" validate:"required"`
	Address        string     `json:"address"        validate:"max=200"`
	PickupPointID  *int       `json:"pickupPointId"`
	BuyNow         *OrderItem `json:"buyNow"         validate:"omitempty"`
}

type Status struct {
	Status string `json:"status" validate:"required"`
}
