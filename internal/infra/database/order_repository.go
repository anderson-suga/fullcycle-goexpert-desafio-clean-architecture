package database

import (
	"database/sql"

	"github.com/anderson-suga/fullcycle-goexpert-desafio-clean-architecture/internal/entity"
)

// OrderRepository implements the OrderRepositoryInterface using a SQL database.
type OrderRepository struct {
	Db *sql.DB
}

// NewOrderRepository creates a new instance of OrderRepository.
func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{Db: db}
}

// Save persists the given order to the database.
func (r *OrderRepository) Save(order *entity.Order) error {
	// Prepare the SQL statement for inserting a new order
	stmt, err := r.Db.Prepare("INSERT INTO orders (id, price, tax, final_price) VALUES (?, ?, ?, ?)")
	if err != nil {
		return err
	}

	// Execute the statement with the order details
	_, err = stmt.Exec(order.ID, order.Price, order.Tax, order.FinalPrice)
	if err != nil {
		return err
	}

	return nil
}

// List retrieves all orders from the database.
func (r *OrderRepository) List() ([]*entity.Order, error) {
	// Query the database for all orders
	rows, err := r.Db.Query("SELECT id, price, tax, final_price FROM orders")
	if err != nil {
		return nil, err
	}

	// Ensure rows are closed after processing
	defer rows.Close()

	// Iterate over the rows and construct the list of orders (slice of pointers)
	var orders []*entity.Order
	for rows.Next() {
		// Scan the row into an Order entity
		order := &entity.Order{}
		if err := rows.Scan(&order.ID, &order.Price, &order.Tax, &order.FinalPrice); err != nil {
			return nil, err
		}

		// Append the order to the list
		orders = append(orders, order)
	}

	return orders, nil
}
