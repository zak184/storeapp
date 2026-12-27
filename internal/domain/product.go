package domain

import "errors"

var (
	ErrProductNotFound   = errors.New("produk tidak ditemukan")
	ErrProduct           = errors.New("tambah produk tidak valid")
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

func AddNewProduct(P []*Product) ([]*Product, error) {
	if len(P) == 0 {
		return nil, ErrProduct
	}

	for i := range P {
	prod := P[i]
	if prod == nil {
		return nil, ErrProduct
	}
	if prod.ID == "" || prod.Price <= 0 || prod.Stock < 0 {
		return nil, ErrProduct
	}
}

	return P, nil

}

// func AddNewProduct(id, sku, nama string, price int64, stk int) (*Product, error) {
// 	if sku == "" {
// 		return nil, ErrProduct
// 	}

// 	if nama == "" {
// 		return nil, ErrProduct
// 	}

// 	if price <= 0 {
// 		return nil, ErrProduct
// 	}

// 	if stk <= 0 {
// 		return nil, ErrProduct
// 	}

// 	return &Product{
// 		ID:    id,
// 		SKU:   sku,
// 		Name:  nama,
// 		Price: price,
// 		Stock: stk,
// 	}, nil

// }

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
