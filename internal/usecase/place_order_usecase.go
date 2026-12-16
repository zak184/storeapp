package usecase

import (
	"storeapp/internal/domain"
	"storeapp/pkg/clock"
)

type PlaceOrderUseCase struct {
	productRepo domain.ProductRepository
	cartRepo    domain.CartRepository
	orderRepo   domain.OrderRepository
	clock       clock.Clock
}

func NewPlaceOrderUseCase(
	productRepo domain.ProductRepository,
	cartRepo domain.CartRepository,
	orderRepo domain.OrderRepository, 
	clk clock.Clock,
) *PlaceOrderUseCase {
	return &PlaceOrderUseCase{
		productRepo: productRepo,
		cartRepo:    cartRepo,
		orderRepo:   orderRepo,
		clock:       clk,
	}
}

func (uc *PlaceOrderUseCase) CreateOrderFromCart(customerID string) (*domain.Order, error) {
	if customerID == "" {
		return nil, domain.ErrInvalidCustomerID
	}

	cart, err := uc.cartRepo.FindByCustomerID(customerID)
	if err != nil {
		return nil, err
	}
	if cart == nil {
		return nil, domain.ErrEmptyCart
	}
	if err := cart.EnsureNotEmpty(); err != nil {
		return nil, err
	}

	reservedProducts := make([]*domain.Product, 0, len(cart.Items))
	orderLines := make([]domain.OrderLine, 0, len(cart.Items))

	for _, item := range cart.Items {
		prod, err := uc.productRepo.FindByID(item.ProductID)
		if err != nil {
			uc.rollbackReservedStock(reservedProducts, cart.Items)
			return nil, err
		}
		if prod == nil {
			uc.rollbackReservedStock(reservedProducts, cart.Items)
			return nil, domain.ErrProductNotFound
		}

		if err := prod.ReserveStock(item.Quantity); err != nil {
			uc.rollbackReservedStock(reservedProducts, cart.Items)
			return nil, err
		}

		reservedProducts = append(reservedProducts, prod)
		orderLines = append(orderLines, domain.OrderLine{
			ProductID:   prod.ID,
			ProductName: prod.Name,
			UnitPrice:   prod.Price,
			Quantity:    item.Quantity,
		})
	}

	for _, prod := range reservedProducts {
		if err := uc.productRepo.Save(prod); err != nil {
			uc.rollbackReservedStock(reservedProducts, cart.Items)
			return nil, err
		}
	}

	order, err := domain.NewPendingOrder(customerID, orderLines, uc.clock.Now())
	if err != nil {
		uc.rollbackReservedStock(reservedProducts, cart.Items)
		return nil, err
	}

	if err := uc.orderRepo.Save(order); err != nil {
		uc.rollbackReservedStock(reservedProducts, cart.Items)
		return nil, err
	}

	cart.ClearItems()
	if err := uc.cartRepo.Save(cart); err != nil {
		return nil, err
	}

	return order, nil
}

func (uc *PlaceOrderUseCase) rollbackReservedStock(reserved []*domain.Product, items []domain.CartItem) {
	qtyByProduct := make(map[string]int, len(items))
	for _, it := range items {
		qtyByProduct[it.ProductID] = it.Quantity
	}
	for _, prod := range reserved {
		if qty, ok := qtyByProduct[prod.ID]; ok {
			_ = prod.ReleaseStock(qty)
			_ = uc.productRepo.Save(prod)
		}
	}
}
