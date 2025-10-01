package cart

import (
	"time"

	"go-shop/internal/product"
)

type AddItemRequest struct {
	ProductID uint `json:"product_id" validate:"required,gt=0"`
	Count     int  `json:"count" validate:"required,gt=0"`
}

type UpdateItemRequest struct {
	Count *int `json:"count" validate:"required,gt=0"`
}

type CartItemResponse struct {
	ID        uint                     `json:"id"`
	ProductID uint                     `json:"product_id"`
	Product   *product.ProductResponse `json:"product,omitempty"`
	Count     int                      `json:"count"`
	LineTotal int64                    `json:"line_total"`
	CreatedAt time.Time                `json:"created_at"`
	UpdatedAt time.Time                `json:"updated_at"`
}

type CartResponse struct {
	ID        uint               `json:"id"`
	UserID    uint               `json:"user_id"`
	Items     []CartItemResponse `json:"items"`
	Total     int64              `json:"total"`
	CreatedAt time.Time          `json:"created_at"`
	UpdatedAt time.Time          `json:"updated_at"`
}

func NewCartItemResponse(item CartItem) CartItemResponse {
	response := CartItemResponse{
		ID:        item.ID,
		ProductID: item.ProductID,
		Count:     item.Count,
		CreatedAt: item.CreatedAt,
		UpdatedAt: item.UpdatedAt,
	}
	if item.Product != nil {
		p := product.NewProductResponse(*item.Product)
		response.Product = &p
		response.LineTotal = p.Price * int64(item.Count)
	}
	return response
}

func NewCartResponse(c Cart) CartResponse {
	items := make([]CartItemResponse, 0, len(c.Items))
	var total int64
	for _, item := range c.Items {
		r := NewCartItemResponse(item)
		total += r.LineTotal
		items = append(items, r)
	}

	return CartResponse{
		ID:        c.ID,
		UserID:    c.UserID,
		Items:     items,
		Total:     total,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
}
