package response

import "github.com/0sokrat0/marketplace/internal/entity"

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type PickupPoint struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address"`
}

type Product struct {
	ID            int     `json:"id"`
	Name          string  `json:"name"`
	Description   string  `json:"description"`
	Price         float64 `json:"price"`
	ImageFileName string  `json:"imageFileName"`
	CategoryID    int     `json:"categoryId"`
	CategoryName  string  `json:"categoryName"`
	Stock         int     `json:"stock"`
	PackSize      *int    `json:"packSize"`
	IsAvailable   bool    `json:"isAvailable"`
	CanBuy        bool    `json:"canBuy"`
	AverageRating float64 `json:"averageRating"`
	ReviewCount   int     `json:"reviewCount"`
}

func NewCategory(c *entity.Category) Category {
	return Category{ID: c.ID, Name: c.Name}
}

func NewCategories(categories []entity.Category) []Category {
	return mapSlice(categories, NewCategory)
}

func NewPickupPoint(p *entity.PickupPoint) PickupPoint {
	return PickupPoint{ID: p.ID, Name: p.Name, Address: p.Address}
}

func NewPickupPoints(points []entity.PickupPoint) []PickupPoint {
	return mapSlice(points, NewPickupPoint)
}

func NewProduct(p *entity.Product) Product {
	return Product{
		ID:            p.ID,
		Name:          p.Name,
		Description:   p.Description,
		Price:         p.Price,
		ImageFileName: p.ImageFileName,
		CategoryID:    p.CategoryID,
		CategoryName:  p.CategoryName,
		Stock:         p.Stock,
		PackSize:      p.PackSize,
		IsAvailable:   p.IsAvailable,
		CanBuy:        p.CanBuy(),
		AverageRating: p.AverageRating,
		ReviewCount:   p.ReviewCount,
	}
}

func NewProducts(products []entity.Product) []Product {
	return mapSlice(products, NewProduct)
}

func mapSlice[T, R any](items []T, f func(*T) R) []R {
	result := make([]R, 0, len(items))

	for i := range items {
		result = append(result, f(&items[i]))
	}

	return result
}
