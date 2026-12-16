package usecase

import (
	"storeapp/internal/domain"
	"storeapp/pkg/clock"
)

type CancelOrderUseCase struct {
	orderRepo   domain.OrderRepository
	productRepo domain.ProductRepository
	clock       clock.Clock
}

func NewCancelOrderUseCase(
	orderRepo domain.OrderRepository,
	productRepo domain.ProductRepository,
	clk clock.Clock,
) *CancelOrderUseCase {
	return &CancelOrderUseCase{
		orderRepo:   orderRepo,
		productRepo: productRepo,
		clock:       clk,
	}
}

func (uc *CancelOrderUseCase) AbortOrderAndRestoreStock(orderID string) (*domain.Order, error) {
	order, err := uc.orderRepo.FindByID(orderID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, domain.ErrOrderNotFound
	}

	if err := order.CancelOrder(uc.clock.Now()); err != nil {
		return nil, err
	}

	for _, line := range order.Lines {
		prod, err := uc.productRepo.FindByID(line.ProductID)
		if err != nil {
			return nil, err
		}
		if prod != nil {
			if err := prod.ReleaseStock(line.Quantity); err != nil {
				return nil, err
			}
			if err := uc.productRepo.Save(prod); err != nil {
				return nil, err
			}
		}
	}

	if err := uc.orderRepo.Save(order); err != nil {
		return nil, err
	}

	return order, nil
}
