package presentation

import (
	"e-commerce-computer-accessories/backend/internal/modules/sales/application"
	"e-commerce-computer-accessories/backend/internal/modules/sales/domain"
	"github.com/gin-gonic/gin"
	"net/http"
)

// SalesHandler handles HTTP endpoints for orders
type SalesHandler struct {
	service *application.SalesService
}

// NewSalesHandler creates a new SalesHandler instance
func NewSalesHandler(service *application.SalesService) *SalesHandler {
	return &SalesHandler{service: service}
}

// RegisterRoutes registers HTTP routes for sales
func (h *SalesHandler) RegisterRoutes(router *gin.RouterGroup) {
	router.POST("/orders", h.CreateOrder)
}

// CreateOrder handles creating orders and returns a response compatible with frontend expectations
func (h *SalesHandler) CreateOrder(c *gin.Context) {
	var req struct {
		Items []domain.OrderItem `json:"items"`
		Name  string             `json:"name"`
		Email string             `json:"email"`
		Addr  string             `json:"address"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    "BAD_REQUEST",
			"message": err.Error(),
		})
		return
	}

	if len(req.Items) == 0 || req.Name == "" || req.Email == "" || req.Addr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    "VALIDATION_ERROR",
			"message": "Missing required fields",
		})
		return
	}

	order, err := h.service.CreateOrder(req.Name, req.Email, req.Addr, req.Items)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    "ORDER_FAILED",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"orderId": order.ID,
		"total":   order.Total,
		"message": "Order created successfully!",
	})
}
