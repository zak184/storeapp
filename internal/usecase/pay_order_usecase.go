package usecase

import (
	"storeapp/internal/domain"
	"storeapp/pkg/clock"
)

type PayOrderUseCase struct {
	orderRepo domain.OrderRepository
	clock     clock.Clock
}

func NewPayOrderUseCase(orderRepo domain.OrderRepository, clk clock.Clock) *PayOrderUseCase {
	return &PayOrderUseCase{
		orderRepo: orderRepo,
		clock:     clk,
	}
}

func (uc *PayOrderUseCase) SettleOrderPayment(orderID string, paidAmount int64) (*domain.Order, error) {
	order, err := uc.orderRepo.FindByID(orderID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, domain.ErrOrderNotFound
	}

	if err := order.CompletePayment(paidAmount, uc.clock.Now()); err != nil {
		return nil, err
	}

	if err := uc.orderRepo.Save(order); err != nil {
		return nil, err
	}

	return order, nil
}
