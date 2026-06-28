package application

import (
	catalogDomain "e-commerce-computer-accessories/backend/internal/modules/catalog/domain"
	"e-commerce-computer-accessories/backend/internal/modules/sales/domain"
	"fmt"
	"time"
)

// SalesService coordinates the checkout and ordering logic
type SalesService struct {
	orderRepo   domain.OrderRepository
	catalogRepo catalogDomain.ProductRepository
}

// NewSalesService initializes SalesService with dependencies
func NewSalesService(orderRepo domain.OrderRepository, catalogRepo catalogDomain.ProductRepository) *SalesService {
	return &SalesService{
		orderRepo:   orderRepo,
		catalogRepo: catalogRepo,
	}
}

// CreateOrder processes customer orders and updates catalog stock
func (s *SalesService) CreateOrder(name, email, address string, items []domain.OrderItem) (domain.Order, error) {
	var total float64
	var orderItems []domain.OrderItem

	for _, item := range items {
		product, err := s.catalogRepo.GetByID(item.ProductID)
		if err != nil {
			return domain.Order{}, fmt.Errorf("product ID %s not found", item.ProductID)
		}

		if product.Stock < item.Quantity {
			return domain.Order{}, fmt.Errorf("insufficient stock for %s", product.Name)
		}

		// Update stock in the catalog module
		err = s.catalogRepo.UpdateStock(item.ProductID, item.Quantity)
		if err != nil {
			return domain.Order{}, err
		}

		total += product.Price * float64(item.Quantity)
		orderItems = append(orderItems, item)
	}

	orderID := fmt.Sprintf("ORD-%d", time.Now().UnixNano()/1e6)
	newOrder := domain.Order{
		ID:        orderID,
		Items:     orderItems,
		Total:     total,
		Name:      name,
		Email:     email,
		Address:   address,
		CreatedAt: time.Now(),
	}

	err := s.orderRepo.Create(newOrder)
	if err != nil {
		return domain.Order{}, err
	}

	return newOrder, nil
}
