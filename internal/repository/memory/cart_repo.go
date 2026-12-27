package memory

import (
	"fmt"
	"sync"

	"storeapp/internal/domain"
)

type CartRepository struct {
	mu    sync.RWMutex
	carts map[string]*domain.Cart
}

func NewCartRepository(initial []*domain.Cart) *CartRepository {
	store := make(map[string]*domain.Cart)
	for _, c := range initial {
		copied := *c
		fmt.Println(copied)
		if c.Items != nil {
			copied.Items = make([]domain.CartItem, len(c.Items))
			copy(copied.Items, c.Items)
		}
		store[c.CustomerID] = &copied
	}
	return &CartRepository{carts: store}
}

func (r *CartRepository) FindByCustomerID(customerID string) (*domain.Cart, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	c, ok := r.carts[customerID]
	if !ok {
		return nil, nil
	}
	copied := *c
	if c.Items != nil {
		copied.Items = make([]domain.CartItem, len(c.Items))
		copy(copied.Items, c.Items)
	}
	return &copied, nil
}

func (r *CartRepository) Save(cart *domain.Cart) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	copied := *cart
	if cart.Items != nil {
		copied.Items = make([]domain.CartItem, len(cart.Items))
		copy(copied.Items, cart.Items)
	}
	r.carts[cart.CustomerID] = &copied
	return nil
}
