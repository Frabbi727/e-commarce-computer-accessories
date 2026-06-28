package infrastructure

import (
	"e-commerce-computer-accessories/backend/internal/modules/catalog/domain"
	"errors"
	"sync"
)

// MemoryProductRepository implements domain.ProductRepository in-memory
type MemoryProductRepository struct {
	mu       sync.RWMutex
	products []domain.Product
}

// NewMemoryProductRepository initializes repository with mock data
func NewMemoryProductRepository() *MemoryProductRepository {
	return &MemoryProductRepository{
		products: []domain.Product{
			{
				ID:          "1",
				Name:        "AeroGlide Wireless Pro Mouse",
				Price:       89.99,
				Description: "Ultra-lightweight ergonomic wireless gaming mouse with 26K DPI optical sensor and 150-hour battery life.",
				Category:    "Mice",
				Image:       "/images/gaming_mouse.png",
				Rating:      4.8,
				Stock:       45,
				Specifications: map[string]string{
					"Sensor":       "AeroOptical 26K",
					"Weight":       "58g",
					"Battery":      "Up to 150 hrs",
					"Connectivity": "2.4GHz / Bluetooth / Wired",
				},
			},
			{
				ID:          "2",
				Name:        "ApexTouch Mechanical Keyboard",
				Price:       159.99,
				Description: "Premium hot-swappable mechanical keyboard with custom pre-lubed linear switches and double-shot PBT keycaps.",
				Category:    "Keyboards",
				Image:       "/images/mechanical_keyboard.png",
				Rating:      4.9,
				Stock:       30,
				Specifications: map[string]string{
					"Switches":  "Linear Touch (Pre-lubed)",
					"Layout":    "75% Compact",
					"Backlight": "Per-key RGB",
					"Hot-swap":  "Yes (3/5-pin)",
				},
			},
			{
				ID:          "3",
				Name:        "Zenith 34-Inch Curved Monitor",
				Price:       499.99,
				Description: "Ultra-wide QHD curved gaming monitor with 165Hz refresh rate, 1ms response time, and HDR400 support.",
				Category:    "Monitors",
				Image:       "/images/curved_monitor.png",
				Rating:      4.7,
				Stock:       12,
				Specifications: map[string]string{
					"Screen Size":  "34 inches",
					"Resolution":   "3440 x 1440 (UWQHD)",
					"Refresh Rate": "165Hz",
					"Panel Type":   "VA Curved 1500R",
				},
			},
			{
				ID:          "4",
				Name:        "AcousticWave H1 ANC Headset",
				Price:       129.99,
				Description: "Immersive gaming headset with active noise cancellation, hi-res spatial audio, and broadcast-grade microphone.",
				Category:    "Audio",
				Image:       "/images/gaming_headset.png",
				Rating:      4.6,
				Stock:       25,
				Specifications: map[string]string{
					"Driver Size": "50mm Neodymium",
					"ANC":         "Hybrid Active",
					"Mic":         "Detachable Cardioid",
					"Battery":     "Up to 40 hrs (ANC off)",
				},
			},
			{
				ID:          "5",
				Name:        "Nexus 4K HDR Web Camera",
				Price:       99.99,
				Description: "Crystal clear 4K ultra-HD web camera with dual auto-focus microphones and adjustable ring light.",
				Category:    "Cameras",
				Image:       "/images/webcam.png",
				Rating:      4.5,
				Stock:       50,
				Specifications: map[string]string{
					"Resolution": "4K at 30fps / 1080p at 60fps",
					"FOV":        "90 degrees wide-angle",
					"Focus":      "Smart Auto-focus",
					"Mount":      "Tripod-ready clip",
				},
			},
			{
				ID:          "6",
				Name:        "Vulcan Pro RGB Mousepad",
				Price:       39.99,
				Description: "Extra large micro-woven cloth gaming mousepad with 360-degree dynamic RGB lighting zones.",
				Category:    "Accessories",
				Image:       "/images/mousepad.png",
				Rating:      4.4,
				Stock:       100,
				Specifications: map[string]string{
					"Dimensions": "900mm x 400mm x 4mm",
					"Material":   "Micro-woven cloth",
					"Lighting":   "2-Zone RGB Custom",
					"Waterproof": "Yes",
				},
			},
		},
	}
}

// GetAll returns all products
func (r *MemoryProductRepository) GetAll() ([]domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	res := make([]domain.Product, len(r.products))
	copy(res, r.products)
	return res, nil
}

// GetByID returns product by ID
func (r *MemoryProductRepository) GetByID(id string) (domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, p := range r.products {
		if p.ID == id {
			return p, nil
		}
	}
	return domain.Product{}, errors.New("product not found")
}

// UpdateStock decrements the stock by quantity
func (r *MemoryProductRepository) UpdateStock(id string, quantity int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, p := range r.products {
		if p.ID == id {
			if r.products[i].Stock < quantity {
				return errors.New("insufficient stock")
			}
			r.products[i].Stock -= quantity
			return nil
		}
	}
	return errors.New("product not found")
}
