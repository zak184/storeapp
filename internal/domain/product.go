package domain

import (
	"errors"
	"fmt"
)

var (
	ErrProductNotFound   = errors.New("produk tidak ditemukan")
	ErrProductFound      = errors.New("produk ditemukan")
	ErrProductF     = errors.New("produk telah ada sebelumnya")
	ErrProduct           = errors.New("tambah produk tidak valid")
	ErrProductAdd        = errors.New("produk sudah terdaftar")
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

func AddNewProduct(products []*Product) ([]*Product, error) {
	if len(products) == 0 {
		return nil, ErrProduct
	}

	for i, prod := range products {
		if prod == nil {
			fmt.Printf("index %d is nil\n", i)
			return nil, ErrProduct
		}
		fmt.Printf("index %d: %+v\n", i, *prod)
		if prod.ID == "" || prod.Price <= 0 || prod.Stock < 0 {
			return nil, ErrProduct
		}
	}

	return products, nil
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

func (p *Product) CheckID(id string) error {
	if p.ID == id {
		return ErrProductAdd
	}
	return nil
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
