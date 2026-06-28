package domain

// Product represents a computer accessory in the catalog
type Product struct {
	ID             string            `json:"id"`
	Name           string            `json:"name"`
	Price          float64           `json:"price"`
	Description    string            `json:"description"`
	Category       string            `json:"category"`
	Image          string            `json:"image"`
	Rating         float64           `json:"rating"`
	Stock          int               `json:"stock"`
	Specifications map[string]string `json:"specifications"`
}

// ProductRepository defines the interface for catalog database operations
type ProductRepository interface {
	GetAll() ([]Product, error)
	GetByID(id string) (Product, error)
	UpdateStock(id string, quantity int) error
}
