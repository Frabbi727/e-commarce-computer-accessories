package main

import (
	"fmt"
	"log"
	"net/http"

	catalogApp "e-commerce-computer-accessories/backend/internal/modules/catalog/application"
	catalogInfra "e-commerce-computer-accessories/backend/internal/modules/catalog/infrastructure"
	catalogPres "e-commerce-computer-accessories/backend/internal/modules/catalog/presentation"
	salesApp "e-commerce-computer-accessories/backend/internal/modules/sales/application"
	salesInfra "e-commerce-computer-accessories/backend/internal/modules/sales/infrastructure"
	salesPres "e-commerce-computer-accessories/backend/internal/modules/sales/presentation"
	"github.com/gin-gonic/gin"
)

func main() {
	// Set Gin mode
	gin.SetMode(gin.DebugMode)

	// Initialize Gin engine
	r := gin.Default()

	// CORS Middleware
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	})

	// Initialize core repositories
	catalogRepo := catalogInfra.NewMemoryProductRepository()
	orderRepo := salesInfra.NewMemoryOrderRepository()

	// Initialize application services
	catalogService := catalogApp.NewCatalogService(catalogRepo)
	salesService := salesApp.NewSalesService(orderRepo, catalogRepo)

	// Initialize handlers
	catalogHandler := catalogPres.NewCatalogHandler(catalogService)
	salesHandler := salesPres.NewSalesHandler(salesService)

	// Register API routes
	api := r.Group("/api")
	{
		catalogHandler.RegisterRoutes(api)
		salesHandler.RegisterRoutes(api)
	}

	// Register /api/v1 routes as per structure.md
	v1 := r.Group("/api/v1")
	{
		catalogHandler.RegisterRoutes(v1)
		salesHandler.RegisterRoutes(v1)
	}

	// Serve frontend static assets
	r.StaticFile("/", "./static/index.html")
	r.StaticFile("/index.html", "./static/index.html")
	r.StaticFile("/style.css", "./static/style.css")
	r.StaticFile("/app.js", "./static/app.js")
	r.StaticFS("/images", http.Dir("./static/images"))

	port := ":8080"
	fmt.Printf("Modular Monolith Server starting on http://localhost%s\n", port)
	if err := r.Run(port); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
