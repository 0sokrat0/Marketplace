package request

type Category struct {
	Name string `json:"name" validate:"required"`
}

type PickupPoint struct {
	Name    string `json:"name"    validate:"required"`
	Address string `json:"address" validate:"required"`
}

type Product struct {
	Name          string  `json:"name"          validate:"required"`
	Description   string  `json:"description"`
	Price         float64 `json:"price"         validate:"gte=0"`
	ImageFileName string  `json:"imageFileName"`
	CategoryID    int     `json:"categoryId"    validate:"required"`
	Stock         int     `json:"stock"         validate:"gte=0"`
	PackSize      *int    `json:"packSize"      validate:"omitempty,gt=0"`
	IsAvailable   bool    `json:"isAvailable"`
}
