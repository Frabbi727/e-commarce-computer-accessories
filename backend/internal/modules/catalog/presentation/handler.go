package presentation

import (
	"e-commerce-computer-accessories/backend/internal/modules/catalog/application"
	"github.com/gin-gonic/gin"
	"net/http"
)

// CatalogHandler handles HTTP endpoints for the catalog module
type CatalogHandler struct {
	service *application.CatalogService
}

// NewCatalogHandler creates a new CatalogHandler
func NewCatalogHandler(service *application.CatalogService) *CatalogHandler {
	return &CatalogHandler{service: service}
}

// RegisterRoutes registers HTTP routes for catalog
func (h *CatalogHandler) RegisterRoutes(router *gin.RouterGroup) {
	router.GET("/products", h.GetProducts)
}

// GetProducts returns the catalog products (maintaining compatibility with frontend expectations)
func (h *CatalogHandler) GetProducts(c *gin.Context) {
	products, err := h.service.GetCatalog()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"code":    "INTERNAL_ERROR",
			"message": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, products)
}
