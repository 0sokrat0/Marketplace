package entity

type Product struct {
	ID            int
	Name          string
	Description   string
	Price         float64
	ImageFileName string
	CategoryID    int
	CategoryName  string
	Stock         int
	PackSize      *int
	IsAvailable   bool
	AverageRating float64
	ReviewCount   int
}

type ProductFilter struct {
	Search     string
	CategoryID int
	MinPrice   *float64
	MaxPrice   *float64
}

func (p *Product) CanBuy() bool { return p.IsAvailable && p.Stock > 0 }

func (p *Product) CheckPurchase(quantity int) error {
	if !p.CanBuy() {
		return ErrProductUnavailable
	}

	if quantity > p.Stock {
		return ErrNotEnoughStock
	}

	return nil
}
