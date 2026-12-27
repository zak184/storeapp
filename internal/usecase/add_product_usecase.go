package usecase

import (
	"storeapp/internal/domain"
	"storeapp/pkg/clock"
)

type AddOrderUseCase struct {
	productRepo domain.ProductAdd
	clock       clock.Clock
}

func NewAddProduct(produk domain.ProductAdd, clk clock.Clock) *AddOrderUseCase {
	return &AddOrderUseCase{
		productRepo: produk,
		clock:       clk,
	}
}

func (uc *AddOrderUseCase) AddNewProduk(p []*domain.Product) error {
	n, err := uc.productRepo.AddNewProduct(p)
	if err != nil {
		return domain.ErrProduct
	}

	status := uc.productRepo.SaveBatch(n)

	if status != nil {
		return domain.ErrProduct
	}

	return nil

}
