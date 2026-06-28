package infrastructure

import (
	"e-commerce-computer-accessories/backend/internal/modules/sales/domain"
	"sync"
)

// MemoryOrderRepository implements domain.OrderRepository in-memory
type MemoryOrderRepository struct {
	mu     sync.RWMutex
	orders []domain.Order
}

// NewMemoryOrderRepository initializes an empty order database
func NewMemoryOrderRepository() *MemoryOrderRepository {
	return &MemoryOrderRepository{
		orders: []domain.Order{},
	}
}

// Create inserts a new order
func (r *MemoryOrderRepository) Create(order domain.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.orders = append(r.orders, order)
	return nil
}

// GetAll returns all orders
func (r *MemoryOrderRepository) GetAll() ([]domain.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	res := make([]domain.Order, len(r.orders))
	copy(res, r.orders)
	return res, nil
}
