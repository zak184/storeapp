package usecase

import (
	"fmt"
	"storeapp/internal/domain"
	"storeapp/pkg/clock"
)

type AddOrderUseCase struct {
	productAdd  domain.ProductAdd
	productRepo domain.ProductRepository
	clock       clock.Clock
}

func NewAddProduct(produkAdd domain.ProductAdd, produkRepo domain.ProductRepository, clk clock.Clock) *AddOrderUseCase {
	return &AddOrderUseCase{
		productAdd:  produkAdd,
		productRepo: produkRepo,
		clock:       clk,
	}
}

func (uc *AddOrderUseCase) AddNewProduk(p []*domain.Product) error {
	errr := uc.checkIDProd(p)

	if errr != nil {
		return domain.ErrProductF
	}

	n, err := uc.productAdd.AddNewProduct(p)
	if err != nil {
		fmt.Println(err)

		return domain.ErrProduct
	}

	status := uc.productAdd.SaveBatch(n)

	if status != nil {
		fmt.Println(status)
		return domain.ErrProduct

	}

	return nil

}

func (uc *AddOrderUseCase) checkIDProd(p []*domain.Product) error {
	// produk := make([]domain.Product, 0, len(p))

	for _, d := range p {
		data, _ := uc.productRepo.FindByID(d.ID)
		if data != nil {
			return domain.ErrProductF
		}
	}

	return nil

}
