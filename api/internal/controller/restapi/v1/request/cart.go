package request

type AddToCart struct {
	ProductID int `json:"productId" validate:"required"`
	Quantity  int `json:"quantity"  validate:"required,min=1"`
}

type Quantity struct {
	Quantity int `json:"quantity" validate:"required,min=1"`
}
