package main

import (
	"context"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	catalogApp "e-commerce-computer-accessories/backend/internal/modules/catalog/application"
	catalogDomain "e-commerce-computer-accessories/backend/internal/modules/catalog/domain"
	catalogInfra "e-commerce-computer-accessories/backend/internal/modules/catalog/infrastructure"
	salesApp "e-commerce-computer-accessories/backend/internal/modules/sales/application"
	salesDomain "e-commerce-computer-accessories/backend/internal/modules/sales/domain"
	salesInfra "e-commerce-computer-accessories/backend/internal/modules/sales/infrastructure"
)

// Shared variables for services
var (
	catalogRepo    = catalogInfra.NewMemoryProductRepository()
	orderRepo      = salesInfra.NewMemoryOrderRepository()
	catalogService = catalogApp.NewCatalogService(catalogRepo)
	salesService   = salesApp.NewSalesService(orderRepo, catalogRepo)
)

// GetProductsInput represents the input for the get_products tool
type GetProductsInput struct{}

// ProductsOutput represents the output for the get_products tool
type ProductsOutput struct {
	Products []catalogDomain.Product `json:"products"`
}

// GetProducts retrieves all products from the catalog module
func GetProducts(ctx context.Context, req *mcp.CallToolRequest, input GetProductsInput) (*mcp.CallToolResult, ProductsOutput, error) {
	products, err := catalogService.GetCatalog()
	if err != nil {
		return nil, ProductsOutput{}, err
	}
	return nil, ProductsOutput{Products: products}, nil
}

// CreateOrderInput represents the input for the create_order tool
type CreateOrderInput struct {
	Name    string                  `json:"name" jsonschema:"the name of the customer"`
	Email   string                  `json:"email" jsonschema:"the email of the customer"`
	Address string                  `json:"address" jsonschema:"the shipping address of the customer"`
	Items   []salesDomain.OrderItem `json:"items" jsonschema:"the items being ordered"`
}

// OrderOutput represents the output for the create_order tool
type OrderOutput struct {
	Success bool    `json:"success"`
	OrderID string  `json:"orderId"`
	Total   float64 `json:"total"`
	Message string  `json:"message"`
}

// CreateOrder creates a new customer order and updates catalog stock
func CreateOrder(ctx context.Context, req *mcp.CallToolRequest, input CreateOrderInput) (*mcp.CallToolResult, OrderOutput, error) {
	order, err := salesService.CreateOrder(input.Name, input.Email, input.Address, input.Items)
	if err != nil {
		return nil, OrderOutput{Success: false, Message: err.Error()}, nil
	}
	return nil, OrderOutput{
		Success: true,
		OrderID: order.ID,
		Total:   order.Total,
		Message: "Order created successfully!",
	}, nil
}

func main() {
	// Create MCP server instance
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "accessories-ecom-mcp",
		Version: "1.0.0",
	}, nil)

	// Add tools to the server
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_products",
		Description: "Retrieve list of all premium computer accessories from the catalog database.",
	}, GetProducts)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "create_order",
		Description: "Submit a new customer order for accessories, verify and update catalog stock, and return the invoice details.",
	}, CreateOrder)

	// Run the server over standard input/output transport
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatalf("MCP Server terminated with error: %v", err)
	}
}
