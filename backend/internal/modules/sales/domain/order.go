package domain

import "time"

// OrderItem represents a product reference inside an order
type OrderItem struct {
	ProductID string `json:"productId"`
	Quantity  int    `json:"quantity"`
}

// Order represents an order placed by a customer
type Order struct {
	ID        string      `json:"id"`
	Items     []OrderItem `json:"items"`
	Total     float64     `json:"total"`
	Name      string      `json:"name"`
	Email     string      `json:"email"`
	Address   string      `json:"address"`
	CreatedAt time.Time   `json:"createdAt"`
}

// OrderRepository defines data operations for orders
type OrderRepository interface {
	Create(order Order) error
	GetAll() ([]Order, error)
}
