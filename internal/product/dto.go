package product

import (
	"go-shop/internal/category"
	"time"
)

type CreateImageRequest struct {
	URL      string `json:"url" validate:"required,min=1,max=2048"`
	Alt      string `json:"alt" validate:"omitempty,max=255"`
	Position int    `json:"position" validate:"omitempty,gte=0"`
}

type UpdateImageRequest struct {
	URL      *string `json:"url" validate:"omitempty,min=1,max=2048"`
	Alt      *string `json:"alt" validate:"omitempty,max=255"`
	Position *int    `json:"position" validate:"omitempty,gte=0"`
}

type ImageResponse struct {
	ID        uint      `json:"id"`
	ProductID uint      `json:"product_id"`
	URL       string    `json:"url"`
	Alt       string    `json:"alt"`
	Position  int       `json:"position"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateProductRequest struct {
	Name       string               `json:"name" validate:"required,max=255"`
	Price      int64                `json:"price" validate:"required,gte=0"`
	Count      int                  `json:"count" validate:"required,gte=0"`
	CategoryID uint                 `json:"category_id" validate:"required,gt=0"`
	Images     []CreateImageRequest `json:"images" validate:"omitempty,dive"`
}

type UpdateProductRequest struct {
	Name       *string `json:"name" validate:"omitempty,min=1,max=255"`
	Price      *int64  `json:"price" validate:"omitempty,gte=0"`
	Count      *int    `json:"count" validate:"omitempty,gte=0"`
	CategoryID *uint   `json:"category_id" validate:"omitempty,gt=0"`
}

type ProductResponse struct {
	ID         uint                       `json:"id"`
	Name       string                     `json:"name"`
	Price      int64                      `json:"price"`
	Count      int                        `json:"count"`
	CategoryID uint                       `json:"category_id"`
	Category   *category.CategoryResponse `json:"category,omitempty"`
	Images     []ImageResponse            `json:"images"`
	CreatedAt  time.Time                  `json:"created_at"`
	UpdatedAt  time.Time                  `json:"updated_at"`
}

func (i CreateImageRequest) ToModel() ProductImage {
	return ProductImage{
		URL:      i.URL,
		Alt:      i.Alt,
		Position: i.Position,
	}
}

func (r UpdateImageRequest) Apply(image *ProductImage) {
	if r.URL != nil {
		image.URL = *r.URL
	}
	if r.Alt != nil {
		image.Alt = *r.Alt
	}
	if r.Position != nil {
		image.Position = *r.Position
	}
}

func NewImageResponse(image ProductImage) ImageResponse {
	return ImageResponse{
		ID:        image.ID,
		ProductID: image.ProductID,
		URL:       image.URL,
		Alt:       image.Alt,
		Position:  image.Position,
		CreatedAt: image.CreatedAt,
		UpdatedAt: image.UpdatedAt,
	}
}

func NewImagesResponse(images []ProductImage) []ImageResponse {
	response := make([]ImageResponse, 0, len(images))
	for _, image := range images {
		response = append(response, NewImageResponse(image))
	}
	return response
}

func (r CreateProductRequest) ToModel() Product {
	images := make([]ProductImage, 0, len(r.Images))
	for _, image := range r.Images {
		images = append(images, image.ToModel())
	}

	return Product{
		Name:       r.Name,
		Price:      r.Price,
		Count:      r.Count,
		CategoryID: r.CategoryID,
		Images:     images,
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
	var cat *category.CategoryResponse
	if p.Category != nil {
		c := category.NewCategoryResponse(*p.Category)
		cat = &c
	}

	return ProductResponse{
		ID:         p.ID,
		Name:       p.Name,
		Price:      p.Price,
		Count:      p.Count,
		CategoryID: p.CategoryID,
		Category:   cat,
		Images:     NewImagesResponse(p.Images),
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
