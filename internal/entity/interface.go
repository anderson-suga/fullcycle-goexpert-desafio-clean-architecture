package entity

// OrderRepositoryInterface defines the methods that any order repository must implement.
type OrderRepositoryInterface interface {
	// Save persists the given order to the repository.
	Save(order *Order) error
	// List retrieves all orders from the repository.
	List() ([]*Order, error)
}
