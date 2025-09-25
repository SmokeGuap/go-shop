package product

import (
	"go-shop/internal/category"
	"time"
)

type CreateProductRequest struct {
	Name       string `json:"name" validate:"required,max=255"`
	Price      int64  `json:"price" validate:"required,gte=0"`
	Count      int    `json:"count" validate:"required,gte=0"`
	CategoryID uint   `json:"category_id" validate:"required,gt=0"`
}

type UpdateProductRequest struct {
	Name       *string `json:"name" validate:"omitempty,min=1,max=255"`
	Price      *int64  `json:"price" validate:"omitempty,gte=0"`
	Count      *int    `json:"count" validate:"omitempty,gte=0"`
	CategoryID *uint   `json:"category_id" validate:"omitempty,gt=0"`
}

type ProductResponse struct {
	ID         uint               `json:"id"`
	Name       string             `json:"name"`
	Price      int64              `json:"price"`
	Count      int                `json:"count"`
	CategoryID uint               `json:"category_id"`
	Category   *category.Category `json:"category,omitempty"`
	CreatedAt  time.Time          `json:"created_at"`
	UpdatedAt  time.Time          `json:"updated_at"`
}

func (r CreateProductRequest) ToModel() Product {
	return Product{
		Name:       r.Name,
		Price:      r.Price,
		Count:      r.Count,
		CategoryID: r.CategoryID,
	}
}

func (r UpdateProductRequest) Apply(p *Product) {
	if r.Name != nil {
		p.Name = *r.Name
	}
	if r.Price != nil {
		p.Price = *r.Price
	}
	if r.Count != nil {
		p.Count = *r.Count
	}
	if r.CategoryID != nil {
		p.CategoryID = *r.CategoryID
	}
}

func NewProductResponse(p Product) ProductResponse {
	return ProductResponse{
		ID:         p.ID,
		Name:       p.Name,
		Price:      p.Price,
		Count:      p.Count,
		CategoryID: p.CategoryID,
		Category:   p.Category,
		CreatedAt:  p.CreatedAt,
		UpdatedAt:  p.UpdatedAt,
	}
}

func NewProductsResponse(products []Product) []ProductResponse {
	response := make([]ProductResponse, 0, len(products))
	for _, p := range products {
		response = append(response, NewProductResponse(p))
	}
	return response
}
