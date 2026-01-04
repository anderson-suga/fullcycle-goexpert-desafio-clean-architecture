package usecase

import "github.com/anderson-suga/fullcycle-goexpert-desafio-clean-architecture/internal/entity"

// ListOrdersOutputDTO represents the data transfer object for listing orders.
type ListOrdersOutputDTO struct {
	ID         string  `json:"id"`
	Price      float64 `json:"price"`
	Tax        float64 `json:"tax"`
	FinalPrice float64 `json:"final_price"`
}

// ListOrdersUseCase handles the listing of orders.
type ListOrdersUseCase struct {
	OrderRepository entity.OrderRepositoryInterface
}

// NewListOrdersUseCase creates a new instance of ListOrdersUseCase.
func NewListOrdersUseCase(OrderRepository entity.OrderRepositoryInterface) *ListOrdersUseCase {
	return &ListOrdersUseCase{
		OrderRepository: OrderRepository,
	}
}

// Execute retrieves all orders and returns them as a list of DTOs.
func (l *ListOrdersUseCase) Execute() ([]ListOrdersOutputDTO, error) {
	// Fetch orders from the repository
	orders, err := l.OrderRepository.List()
	if err != nil {
		return nil, err
	}

	// Map orders to output DTOs
	var ordersOutput []ListOrdersOutputDTO
	for _, order := range orders {
		// Append each order to the output list
		ordersOutput = append(ordersOutput, ListOrdersOutputDTO{
			ID:         order.ID,
			Price:      order.Price,
			Tax:        order.Tax,
			FinalPrice: order.FinalPrice,
		})
	}

	return ordersOutput, nil
}