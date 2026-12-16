package memory

import (
	"sync"

	"storeapp/internal/domain"
)

type OrderRepository struct {
	mu     sync.RWMutex
	orders map[string]*domain.Order
}

func NewOrderRepository() *OrderRepository {
	return &OrderRepository{
		orders: make(map[string]*domain.Order),
	}
}

func (r *OrderRepository) FindByID(id string) (*domain.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	o, ok := r.orders[id]
	if !ok {
		return nil, nil
	}
	copied := *o
	if o.Lines != nil {
		copied.Lines = make([]domain.OrderLine, len(o.Lines))
		copy(copied.Lines, o.Lines)
	}
	return &copied, nil
}

func (r *OrderRepository) Save(order *domain.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	copied := *order
	if order.Lines != nil {
		copied.Lines = make([]domain.OrderLine, len(order.Lines))
		copy(copied.Lines, order.Lines)
	}
	r.orders[order.ID] = &copied
	return nil
}
