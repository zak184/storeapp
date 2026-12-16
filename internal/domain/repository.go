package domain

type ProductRepository interface {
	FindByID(id string) (*Product, error)
	Save(product *Product) error
}

type CartRepository interface {
	FindByCustomerID(customerID string) (*Cart, error)
	Save(cart *Cart) error
}

type OrderRepository interface {
	FindByID(id string) (*Order, error)
	Save(order *Order) error
}
