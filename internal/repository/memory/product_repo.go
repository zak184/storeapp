package memory

import (
	"sync"

	"storeapp/internal/domain"
)

type ProductRepository struct {
	mu       sync.RWMutex
	products []*domain.Product
}

func NewProductRepository() *ProductRepository {
	return &ProductRepository{
		products: make([]*domain.Product, 0),
	}
}

// Compile-time check: memastikan *ProductRepository memenuhi interface domain.ProductAdd.
var _ domain.ProductAdd = (*ProductRepository)(nil)

func (r *ProductRepository) AddNewProduct(p []*domain.Product) ([]*domain.Product, error) {
	validated, err := domain.AddNewProduct(p)
	if err != nil {
		return nil, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.products = append(r.products, validated...)
	return validated, nil
}

func (r *ProductRepository) FindByID(id string) (*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, p := range r.products {
		if p != nil && p.ID == id {
			copied := *p
			return &copied, nil
		}
	}

	return nil, domain.ErrProductNotFound
}

func (r *ProductRepository) Save(product *domain.Product) error {
	if product == nil || product.ID == "" {
		return domain.ErrProduct
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	copied := *product
	for i, existing := range r.products {
		if existing != nil && existing.ID == product.ID {
			r.products[i] = &copied
			return nil
		}
	}

	r.products = append(r.products, &copied)
	return nil
}

func (r *ProductRepository) SaveBatch(initial []*domain.Product) error {
	validated, err := domain.AddNewProduct(initial)
	if err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.products = append(r.products, validated...)
	return nil
}
