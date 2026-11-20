package response

import "github.com/0sokrat0/marketplace/internal/entity"

type CartItem struct {
	ProductID     int     `json:"productId"`
	Name          string  `json:"name"`
	ImageFileName string  `json:"imageFileName"`
	Price         float64 `json:"price"`
	Quantity      int     `json:"quantity"`
	Stock         int     `json:"stock"`
	CanBuy        bool    `json:"canBuy"`
	LineTotal     float64 `json:"lineTotal"`
}

type Cart struct {
	Items []CartItem `json:"items"`
	Total float64    `json:"total"`
}

func NewCart(c *entity.Cart) Cart {
	items := mapSlice(c.Items, func(i *entity.CartItem) CartItem {
		return CartItem{
			ProductID:     i.Product.ID,
			Name:          i.Product.Name,
			ImageFileName: i.Product.ImageFileName,
			Price:         i.Product.Price,
			Quantity:      i.Quantity,
			Stock:         i.Product.Stock,
			CanBuy:        i.Product.CanBuy(),
			LineTotal:     i.LineTotal(),
		}
	})

	return Cart{Items: items, Total: c.Total()}
}
