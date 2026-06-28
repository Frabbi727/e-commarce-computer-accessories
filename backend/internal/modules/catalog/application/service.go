package application

import (
	"e-commerce-computer-accessories/backend/internal/modules/catalog/domain"
)

// CatalogService handles catalog use cases
type CatalogService struct {
	repo domain.ProductRepository
}

// NewCatalogService creates a new CatalogService
func NewCatalogService(repo domain.ProductRepository) *CatalogService {
	return &CatalogService{repo: repo}
}

// GetCatalog retrieves all products
func (s *CatalogService) GetCatalog() ([]domain.Product, error) {
	return s.repo.GetAll()
}

// GetProduct retrieves a single product by ID
func (s *CatalogService) GetProduct(id string) (domain.Product, error) {
	return s.repo.GetByID(id)
}
