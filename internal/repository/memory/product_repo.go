package memory

import (
	"sync"

	"storeapp/internal/domain"
)

type ProductRepository struct {
	mu       sync.RWMutex
	products map[string]*domain.Product
}

func NewProductRepository(initial []*domain.Product) *ProductRepository {
	store := make(map[string]*domain.Product)
	for _, p := range initial {
		copied := *p
		store[p.ID] = &copied
	}
	return &ProductRepository{products: store}
}

func (r *ProductRepository) FindByID(id string) (*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	p, ok := r.products[id]
	if !ok {
		return nil, nil
	}
	copied := *p
	return &copied, nil
}

func (r *ProductRepository) SaveBatch(initial []*domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, p := range initial {
		copied := *p
		r.products[p.ID] = &copied
	}

	return nil
}

func (r *ProductRepository) Save(product *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	copied := *product
	r.products[product.ID] = &copied
	return nil
}
