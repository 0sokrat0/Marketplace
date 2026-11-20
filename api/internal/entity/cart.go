package entity

type CartItem struct {
	Product  Product
	Quantity int
}

type Cart struct {
	Items []CartItem
}

func (i *CartItem) LineTotal() float64 { return Round2(i.Product.Price * float64(i.Quantity)) }

func (c *Cart) Total() float64 {
	total := 0.0
	for i := range c.Items {
		total += c.Items[i].LineTotal()
	}

	return Round2(total)
}
