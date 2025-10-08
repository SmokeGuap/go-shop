package product

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"go-shop/internal/category"

	"gorm.io/gorm"
)

type stubRepository struct {
	getAllFunc      func(ctx context.Context) ([]Product, error)
	getByIDFunc     func(ctx context.Context, id int) (Product, error)
	createFunc      func(ctx context.Context, p *Product) error
	updateFunc      func(ctx context.Context, p *Product) error
	deleteFunc      func(ctx context.Context, id int) error
	getImageFunc    func(ctx context.Context, productID int, imageID int) (ProductImage, error)
	createImageFunc func(ctx context.Context, productID int, image *ProductImage) error
	updateImageFunc func(ctx context.Context, productID int, image *ProductImage) error
	deleteImageFunc func(ctx context.Context, productID int, imageID int) error
}

func (s *stubRepository) GetAll(ctx context.Context) ([]Product, error) {
	if s.getAllFunc != nil {
		return s.getAllFunc(ctx)
	}
	return nil, nil
}

func (s *stubRepository) GetByID(ctx context.Context, id int) (Product, error) {
	if s.getByIDFunc != nil {
		return s.getByIDFunc(ctx, id)
	}
	return Product{}, nil
}

func (s *stubRepository) Create(ctx context.Context, p *Product) error {
	if s.createFunc != nil {
		return s.createFunc(ctx, p)
	}
	return nil
}

func (s *stubRepository) Update(ctx context.Context, p *Product) error {
	if s.updateFunc != nil {
		return s.updateFunc(ctx, p)
	}
	return nil
}

func (s *stubRepository) Delete(ctx context.Context, id int) error {
	if s.deleteFunc != nil {
		return s.deleteFunc(ctx, id)
	}
	return nil
}

func (s *stubRepository) GetImage(ctx context.Context, productID int, imageID int) (ProductImage, error) {
	if s.getImageFunc != nil {
		return s.getImageFunc(ctx, productID, imageID)
	}
	return ProductImage{}, nil
}

func (s *stubRepository) CreateImage(ctx context.Context, productID int, image *ProductImage) error {
	if s.createImageFunc != nil {
		return s.createImageFunc(ctx, productID, image)
	}
	return nil
}

func (s *stubRepository) UpdateImage(ctx context.Context, productID int, image *ProductImage) error {
	if s.updateImageFunc != nil {
		return s.updateImageFunc(ctx, productID, image)
	}
	return nil
}

func (s *stubRepository) DeleteImage(ctx context.Context, productID int, imageID int) error {
	if s.deleteImageFunc != nil {
		return s.deleteImageFunc(ctx, productID, imageID)
	}
	return nil
}

func stubCategory(id uint) *category.Category {
	return &category.Category{Model: gorm.Model{ID: id}, Name: "Stub category"}
}

func TestProductHandler_GetProducts(t *testing.T) {
	tests := []struct {
		name       string
		stub       *stubRepository
		wantStatus int
	}{
		{
			name: "successfully gets product list",
			stub: &stubRepository{
				getAllFunc: func(ctx context.Context) ([]Product, error) {
					return []Product{
						{
							Model:      gorm.Model{ID: 1},
							Name:       "Mechanical Keyboard",
							Price:      100,
							Count:      10,
							CategoryID: 2,
							Category:   stubCategory(2),
							Images: []ProductImage{
								{Model: gorm.Model{ID: 1}, ProductID: 1, URL: "/upload/kb1.jpg", Position: 0},
							},
						},
					}, nil
				},
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "database error",
			stub: &stubRepository{
				getAllFunc: func(ctx context.Context) ([]Product, error) {
					return nil, errors.New("db error")
				},
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewProductHandler(tt.stub, nil)

			req := httptest.NewRequest(http.MethodGet, "/products", nil)
			rec := httptest.NewRecorder()

			h.GetProducts(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, rec.Code)
			}
		})
	}
}

func TestProductHandler_GetProductByID(t *testing.T) {
	tests := []struct {
		name       string
		pathID     string
		stub       *stubRepository
		wantStatus int
	}{
		{
			name:   "product found",
			pathID: "1",
			stub: &stubRepository{
				getByIDFunc: func(ctx context.Context, id int) (Product, error) {
					return Product{
						Model:      gorm.Model{ID: uint(id)},
						Name:       "Gaming Mouse",
						Price:      5900,
						Count:      5,
						CategoryID: 3,
						Category:   stubCategory(3),
					}, nil
				},
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "invalid ID",
			pathID:     "invalid",
			stub:       &stubRepository{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:   "product not found",
			pathID: "404",
			stub: &stubRepository{
				getByIDFunc: func(ctx context.Context, id int) (Product, error) {
					return Product{}, ErrNotFound
				},
			},
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewProductHandler(tt.stub, nil)

			req := httptest.NewRequest(http.MethodGet, "/products/"+tt.pathID, nil)
			req.SetPathValue("id", tt.pathID)
			rec := httptest.NewRecorder()

			h.GetProductByID(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, rec.Code)
			}
		})
	}
}

func TestProductHandler_CreateProduct(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		stub       *stubRepository
		wantStatus int
	}{
		{
			name: "successfully creates product",
			body: `{"name": "Monitor 27", "price": 35000, "count": 4, "category_id": 1}`,
			stub: &stubRepository{
				createFunc: func(ctx context.Context, p *Product) error {
					p.ID = 15
					p.Category = stubCategory(p.CategoryID)
					return nil
				},
			},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "validation error (empty name / negative price)",
			body:       `{"name": "", "price": -100, "count": 1, "category_id": 1}`,
			stub:       &stubRepository{},
			wantStatus: http.StatusUnprocessableEntity,
		},
		{
			name: "database error on insert",
			body: `{"name": "Monitor 27", "price": 35000, "count": 4, "category_id": 1}`,
			stub: &stubRepository{
				createFunc: func(ctx context.Context, p *Product) error {
					return errors.New("insert failed")
				},
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewProductHandler(tt.stub, nil)

			req := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			h.CreateProduct(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d; response: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestProductHandler_UpdateProduct(t *testing.T) {
	tests := []struct {
		name       string
		pathID     string
		body       string
		stub       *stubRepository
		wantStatus int
	}{
		{
			name:   "successfully updates product",
			pathID: "1",
			body:   `{"name": "Updated Name", "price": 40000, "count": 8, "category_id": 1}`,
			stub: &stubRepository{
				getByIDFunc: func(ctx context.Context, id int) (Product, error) {
					return Product{
						Model:      gorm.Model{ID: uint(id)},
						Name:       "Old Name",
						Price:      35000,
						Count:      4,
						CategoryID: 1,
						Category:   stubCategory(1),
					}, nil
				},
				updateFunc: func(ctx context.Context, p *Product) error {
					if p.Name != "Updated Name" {
						return errors.New("changes were not applied to the model")
					}
					return nil
				},
			},
			wantStatus: http.StatusOK,
		},
		{
			name:   "product to update not found",
			pathID: "99",
			body:   `{"name": "Updated Name", "price": 40000, "count": 8, "category_id": 1}`,
			stub: &stubRepository{
				getByIDFunc: func(ctx context.Context, id int) (Product, error) {
					return Product{}, ErrNotFound
				},
			},
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewProductHandler(tt.stub, nil)

			req := httptest.NewRequest(http.MethodPut, "/products/"+tt.pathID, bytes.NewBufferString(tt.body))
			req.SetPathValue("id", tt.pathID)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			h.UpdateProduct(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d; response: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
		})
	}
}
