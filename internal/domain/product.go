package domain

import "errors"

var (
	ErrProductNotFound   = errors.New("produk tidak ditemukan")
	ErrInvalidQty        = errors.New("jumlah produk harus lebih dari 0")
	ErrInsufficientStock = errors.New("stok produk tidak mencukupi")
)

type Product struct {
	ID    string
	SKU   string
	Name  string
	Price int64
	Stock int
}

// Aturan Entity: mengurangi stok saat checkout
func (p *Product) ReserveStock(qty int) error {
	if qty <= 0 {
		return ErrInvalidQty
	}
	if p.Stock-qty < 0 {
		return ErrInsufficientStock
	}
	p.Stock -= qty
	return nil
}

// Aturan Entity: mengembalikan stok saat order dibatalkan
func (p *Product) ReleaseStock(qty int) error {
	if qty <= 0 {
		return ErrInvalidQty
	}
	p.Stock += qty
	return nil
}
