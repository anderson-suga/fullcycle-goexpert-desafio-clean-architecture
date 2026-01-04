package entity

import "errors"

// Order represents a customer's order with pricing details
type Order struct {
	ID         string
	Price      float64
	Tax        float64
	FinalPrice float64
}

// NewOrder creates a new Order instance and validates it
func NewOrder(id string, price float64, tax float64) (*Order, error) {
	// Create a new Order instance
	order := &Order{
		ID:    id,
		Price: price,
		Tax:   tax,
	}

	// Validate the Order instance
	err := order.IsValid()
	if err != nil {
		return nil, err
	}

	return order, nil
}

// IsValid checks if the Order instance has valid data
func (o *Order) IsValid() error {
	// Validate ID is not empty
	if o.ID == "" {
		return errors.New("invalid id")
	}

	// Validate price to be greater than zero
	if o.Price <= 0 {
		return errors.New("invalid price")
	}

	// Validate tax to be greater than zero
	if o.Tax <= 0 {
		return errors.New("invalid tax")
	}
	return nil
}

// CalculateFinalPrice computes the final price of the order
func (o *Order) CalculateFinalPrice() error {
	// Calculate final price as the sum of price and tax
	o.FinalPrice = o.Price + o.Tax

	// Validate the Order instance after calculation
	err := o.IsValid()

	// Return any validation error
	if err != nil {
		return err
	}

	return nil
}
