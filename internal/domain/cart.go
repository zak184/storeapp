package domain

import "errors"

var (
	ErrEmptyCart = errors.New("keranjang belanja kosong")
)

type CartItem struct {
	ProductID string
	Quantity  int
}

type Cart struct {
	CustomerID string
	Items      []CartItem
}

func (c *Cart) EnsureNotEmpty() error {
	if len(c.Items) == 0 {
		return ErrEmptyCart
	}
	for _, item := range c.Items {
		if item.ProductID == "" || item.Quantity <= 0 {
			return ErrInvalidQty
		}
	}
	return nil
}

func (c *Cart) ClearItems() {
	c.Items = nil
}
