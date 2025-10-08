package cart

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go-shop/internal/auth"
	"go-shop/internal/category"
	"go-shop/internal/product"

	"gorm.io/gorm"
)

type stubRepository struct {
	getByUserIDFunc  func(ctx context.Context, userID uint) (Cart, error)
	createFunc       func(ctx context.Context, c *Cart) error
	saveItemFunc     func(ctx context.Context, item *CartItem) error
	addItemFunc      func(ctx context.Context, cartID uint, productID uint, count int) error
	setItemCountFunc func(ctx context.Context, cartID uint, itemID uint, count int) error
	deleteItemFunc   func(ctx context.Context, cartID uint, itemID uint) error
	deleteFunc       func(ctx context.Context, userID uint) error
}

func (s *stubRepository) GetByUserID(ctx context.Context, userID uint) (Cart, error) {
	if s.getByUserIDFunc != nil {
		return s.getByUserIDFunc(ctx, userID)
	}
	return Cart{}, ErrNotFound
}

func (s *stubRepository) Create(ctx context.Context, c *Cart) error {
	if s.createFunc != nil {
		return s.createFunc(ctx, c)
	}
	return nil
}

func (s *stubRepository) SaveItem(ctx context.Context, item *CartItem) error {
	if s.saveItemFunc != nil {
		return s.saveItemFunc(ctx, item)
	}
	return nil
}

func (s *stubRepository) AddItem(ctx context.Context, cartID uint, productID uint, count int) error {
	if s.addItemFunc != nil {
		return s.addItemFunc(ctx, cartID, productID, count)
	}
	return nil
}

func (s *stubRepository) SetItemCount(ctx context.Context, cartID uint, itemID uint, count int) error {
	if s.setItemCountFunc != nil {
		return s.setItemCountFunc(ctx, cartID, itemID, count)
	}
	return nil
}

func (s *stubRepository) DeleteItem(ctx context.Context, cartID uint, itemID uint) error {
	if s.deleteItemFunc != nil {
		return s.deleteItemFunc(ctx, cartID, itemID)
	}
	return nil
}

func (s *stubRepository) Delete(ctx context.Context, userID uint) error {
	if s.deleteFunc != nil {
		return s.deleteFunc(ctx, userID)
	}
	return nil
}

type stubProductProvider struct {
	getByIDFunc func(ctx context.Context, id int) (product.Product, error)
}

func (s *stubProductProvider) GetByID(ctx context.Context, id int) (product.Product, error) {
	if s.getByIDFunc != nil {
		return s.getByIDFunc(ctx, id)
	}
	return product.Product{}, nil
}

func testProduct() product.Product {
	return product.Product{
		Model:      gorm.Model{ID: 1},
		Name:       "Mechanical Keyboard",
		Price:      1000,
		Count:      10,
		CategoryID: 1,
		Category:   &category.Category{Model: gorm.Model{ID: 1}, Name: "Electronics"},
	}
}

func cartWithItem(count int) Cart {
	p := testProduct()
	return Cart{
		Model:  gorm.Model{ID: 1},
		UserID: 7,
		Items: []CartItem{
			{
				Model:     gorm.Model{ID: 2},
				CartID:    1,
				ProductID: p.ID,
				Product:   &p,
				Count:     count,
			},
		},
	}
}

func cartRequest(method, target, body, itemID string, authenticated bool) *http.Request {
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	if authenticated {
		r = r.WithContext(auth.WithClaims(r.Context(), auth.TokenClaims{UserID: 7, Role: "user"}))
	}
	if itemID != "" {
		r.SetPathValue("id", itemID)
	}
	return r
}

func decodeCartResponse(t *testing.T, rec *httptest.ResponseRecorder) CartResponse {
	t.Helper()
	var body CartResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return body
}

func TestCartHandler_GetCart(t *testing.T) {
	tests := []struct {
		name           string
		authenticated  bool
		stub           *stubRepository
		wantStatus     int
		wantTotal      int64
		wantItemsCount int
	}{
		{
			name:          "successfully gets cart",
			authenticated: true,
			stub: &stubRepository{
				getByUserIDFunc: func(ctx context.Context, userID uint) (Cart, error) {
					return cartWithItem(2), nil
				},
			},
			wantStatus:     http.StatusOK,
			wantTotal:      2000,
			wantItemsCount: 1,
		},
		{
			name:          "missing cart returns empty cart",
			authenticated: true,
			stub:          &stubRepository{},
			wantStatus:    http.StatusOK,
		},
		{
			name:          "database error",
			authenticated: true,
			stub: &stubRepository{
				getByUserIDFunc: func(ctx context.Context, userID uint) (Cart, error) {
					return Cart{}, errors.New("db error")
				},
			},
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "unauthorized",
			stub:       &stubRepository{},
			wantStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewService(tt.stub, &stubProductProvider{})
			h := NewHandler(service)
			req := cartRequest(http.MethodGet, "/cart", "", "", tt.authenticated)
			rec := httptest.NewRecorder()

			h.GetCart(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d; response: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if tt.wantStatus != http.StatusOK {
				return
			}
			body := decodeCartResponse(t, rec)
			if body.Total != tt.wantTotal || len(body.Items) != tt.wantItemsCount {
				t.Errorf("response = %+v, want total %d and %d items", body, tt.wantTotal, tt.wantItemsCount)
			}
		})
	}
}

func TestCartHandler_CreateCart(t *testing.T) {
	tests := []struct {
		name          string
		authenticated bool
		stub          *stubRepository
		wantStatus    int
	}{
		{
			name:          "successfully creates cart",
			authenticated: true,
			stub: &stubRepository{
				createFunc: func(ctx context.Context, c *Cart) error {
					c.ID = 1
					return nil
				},
			},
			wantStatus: http.StatusCreated,
		},
		{
			name:          "existing cart",
			authenticated: true,
			stub: &stubRepository{
				getByUserIDFunc: func(ctx context.Context, userID uint) (Cart, error) {
					return cartWithItem(1), nil
				},
			},
			wantStatus: http.StatusOK,
		},
		{
			name:          "database error",
			authenticated: true,
			stub: &stubRepository{
				getByUserIDFunc: func(ctx context.Context, userID uint) (Cart, error) {
					return Cart{}, errors.New("db error")
				},
			},
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "unauthorized",
			stub:       &stubRepository{},
			wantStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewService(tt.stub, &stubProductProvider{})
			h := NewHandler(service)
			req := cartRequest(http.MethodPost, "/cart", "", "", tt.authenticated)
			rec := httptest.NewRecorder()

			h.CreateCart(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d; response: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestCartHandler_AddItem(t *testing.T) {
	validBody := `{"product_id":1,"count":2}`

	tests := []struct {
		name          string
		body          string
		authenticated bool
		arrange       func(*stubRepository, *stubProductProvider)
		wantStatus    int
		wantTotal     int64
	}{
		{
			name:          "successfully adds item",
			body:          validBody,
			authenticated: true,
			arrange: func(repo *stubRepository, products *stubProductProvider) {
				var stored Cart
				exists := false
				repo.getByUserIDFunc = func(ctx context.Context, userID uint) (Cart, error) {
					if !exists {
						return Cart{}, ErrNotFound
					}
					return stored, nil
				}
				repo.createFunc = func(ctx context.Context, c *Cart) error {
					c.ID = 1
					stored = *c
					exists = true
					return nil
				}
				repo.addItemFunc = func(ctx context.Context, cartID uint, productID uint, count int) error {
					p := testProduct()
					stored.Items = append(stored.Items, CartItem{
						Model:     gorm.Model{ID: 2},
						CartID:    cartID,
						ProductID: productID,
						Product:   &p,
						Count:     count,
					})
					return nil
				}
				products.getByIDFunc = func(ctx context.Context, id int) (product.Product, error) {
					return testProduct(), nil
				}
			},
			wantStatus: http.StatusOK,
			wantTotal:  2000,
		},
		{
			name:          "invalid JSON",
			body:          `{"product_id":`,
			authenticated: true,
			wantStatus:    http.StatusBadRequest,
		},
		{
			name:          "validation error",
			body:          `{"product_id":0,"count":0}`,
			authenticated: true,
			wantStatus:    http.StatusUnprocessableEntity,
		},
		{
			name:          "product not found",
			body:          validBody,
			authenticated: true,
			arrange: func(repo *stubRepository, products *stubProductProvider) {
				products.getByIDFunc = func(ctx context.Context, id int) (product.Product, error) {
					return product.Product{}, product.ErrNotFound
				}
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name:          "product provider error",
			body:          validBody,
			authenticated: true,
			arrange: func(repo *stubRepository, products *stubProductProvider) {
				products.getByIDFunc = func(ctx context.Context, id int) (product.Product, error) {
					return product.Product{}, errors.New("db error")
				}
			},
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:          "insufficient stock",
			body:          validBody,
			authenticated: true,
			arrange: func(repo *stubRepository, products *stubProductProvider) {
				repo.addItemFunc = func(ctx context.Context, cartID uint, productID uint, count int) error {
					return ErrInsufficientStock
				}
			},
			wantStatus: http.StatusConflict,
		},
		{
			name:       "unauthorized",
			body:       validBody,
			wantStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &stubRepository{}
			products := &stubProductProvider{}
			if tt.arrange != nil {
				tt.arrange(repo, products)
			}
			h := NewHandler(NewService(repo, products))
			req := cartRequest(http.MethodPost, "/cart/items", tt.body, "", tt.authenticated)
			rec := httptest.NewRecorder()

			h.AddItem(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d; response: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if tt.wantStatus == http.StatusOK {
				body := decodeCartResponse(t, rec)
				if body.Total != tt.wantTotal || len(body.Items) != 1 {
					t.Errorf("response = %+v, want total %d and one item", body, tt.wantTotal)
				}
			}
		})
	}
}

func TestCartHandler_UpdateItem(t *testing.T) {
	validBody := `{"count":3}`

	tests := []struct {
		name          string
		itemID        string
		body          string
		authenticated bool
		arrange       func(*stubRepository)
		wantStatus    int
		wantTotal     int64
	}{
		{
			name:          "successfully updates item",
			itemID:        "2",
			body:          validBody,
			authenticated: true,
			arrange: func(repo *stubRepository) {
				stored := cartWithItem(1)
				repo.getByUserIDFunc = func(ctx context.Context, userID uint) (Cart, error) {
					return stored, nil
				}
				repo.setItemCountFunc = func(ctx context.Context, cartID uint, itemID uint, count int) error {
					stored.Items[0].Count = count
					return nil
				}
			},
			wantStatus: http.StatusOK,
			wantTotal:  3000,
		},
		{
			name:          "invalid item ID",
			itemID:        "invalid",
			body:          validBody,
			authenticated: true,
			wantStatus:    http.StatusBadRequest,
		},
		{
			name:          "invalid JSON",
			itemID:        "2",
			body:          `{"count":`,
			authenticated: true,
			wantStatus:    http.StatusBadRequest,
		},
		{
			name:          "validation error",
			itemID:        "2",
			body:          `{"count":0}`,
			authenticated: true,
			wantStatus:    http.StatusUnprocessableEntity,
		},
		{
			name:          "cart not found",
			itemID:        "2",
			body:          validBody,
			authenticated: true,
			wantStatus:    http.StatusNotFound,
		},
		{
			name:          "item not found",
			itemID:        "2",
			body:          validBody,
			authenticated: true,
			arrange: func(repo *stubRepository) {
				repo.getByUserIDFunc = func(ctx context.Context, userID uint) (Cart, error) {
					return cartWithItem(1), nil
				}
				repo.setItemCountFunc = func(ctx context.Context, cartID uint, itemID uint, count int) error {
					return ErrItemNotFound
				}
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name:          "insufficient stock",
			itemID:        "2",
			body:          validBody,
			authenticated: true,
			arrange: func(repo *stubRepository) {
				repo.getByUserIDFunc = func(ctx context.Context, userID uint) (Cart, error) {
					return cartWithItem(1), nil
				}
				repo.setItemCountFunc = func(ctx context.Context, cartID uint, itemID uint, count int) error {
					return ErrInsufficientStock
				}
			},
			wantStatus: http.StatusConflict,
		},
		{
			name:          "database error",
			itemID:        "2",
			body:          validBody,
			authenticated: true,
			arrange: func(repo *stubRepository) {
				repo.getByUserIDFunc = func(ctx context.Context, userID uint) (Cart, error) {
					return cartWithItem(1), nil
				}
				repo.setItemCountFunc = func(ctx context.Context, cartID uint, itemID uint, count int) error {
					return errors.New("db error")
				}
			},
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "unauthorized",
			itemID:     "2",
			body:       validBody,
			wantStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &stubRepository{}
			if tt.arrange != nil {
				tt.arrange(repo)
			}
			h := NewHandler(NewService(repo, &stubProductProvider{}))
			req := cartRequest(http.MethodPut, "/cart/items/"+tt.itemID, tt.body, tt.itemID, tt.authenticated)
			rec := httptest.NewRecorder()

			h.UpdateItem(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d; response: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if tt.wantStatus == http.StatusOK {
				body := decodeCartResponse(t, rec)
				if body.Total != tt.wantTotal {
					t.Errorf("total = %d, want %d", body.Total, tt.wantTotal)
				}
			}
		})
	}
}

func TestCartHandler_RemoveItem(t *testing.T) {
	tests := []struct {
		name          string
		itemID        string
		authenticated bool
		arrange       func(*stubRepository)
		wantStatus    int
		wantItems     int
	}{
		{
			name:          "successfully removes item",
			itemID:        "2",
			authenticated: true,
			arrange: func(repo *stubRepository) {
				stored := cartWithItem(2)
				repo.getByUserIDFunc = func(ctx context.Context, userID uint) (Cart, error) {
					return stored, nil
				}
				repo.deleteItemFunc = func(ctx context.Context, cartID uint, itemID uint) error {
					stored.Items = nil
					return nil
				}
			},
			wantStatus: http.StatusOK,
		},
		{
			name:          "invalid item ID",
			itemID:        "invalid",
			authenticated: true,
			wantStatus:    http.StatusBadRequest,
		},
		{
			name:          "cart not found",
			itemID:        "2",
			authenticated: true,
			wantStatus:    http.StatusNotFound,
		},
		{
			name:          "item not found",
			itemID:        "2",
			authenticated: true,
			arrange: func(repo *stubRepository) {
				repo.getByUserIDFunc = func(ctx context.Context, userID uint) (Cart, error) {
					return cartWithItem(2), nil
				}
				repo.deleteItemFunc = func(ctx context.Context, cartID uint, itemID uint) error {
					return ErrItemNotFound
				}
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name:          "database error",
			itemID:        "2",
			authenticated: true,
			arrange: func(repo *stubRepository) {
				repo.getByUserIDFunc = func(ctx context.Context, userID uint) (Cart, error) {
					return cartWithItem(2), nil
				}
				repo.deleteItemFunc = func(ctx context.Context, cartID uint, itemID uint) error {
					return errors.New("db error")
				}
			},
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "unauthorized",
			itemID:     "2",
			wantStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &stubRepository{}
			if tt.arrange != nil {
				tt.arrange(repo)
			}
			h := NewHandler(NewService(repo, &stubProductProvider{}))
			req := cartRequest(http.MethodDelete, "/cart/items/"+tt.itemID, "", tt.itemID, tt.authenticated)
			rec := httptest.NewRecorder()

			h.RemoveItem(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d; response: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if tt.wantStatus == http.StatusOK {
				body := decodeCartResponse(t, rec)
				if len(body.Items) != tt.wantItems || body.Total != 0 {
					t.Errorf("response = %+v, want empty cart", body)
				}
			}
		})
	}
}

func TestCartHandler_DeleteCart(t *testing.T) {
	tests := []struct {
		name          string
		authenticated bool
		stub          *stubRepository
		wantStatus    int
	}{
		{
			name:          "successfully deletes cart",
			authenticated: true,
			stub:          &stubRepository{},
			wantStatus:    http.StatusNoContent,
		},
		{
			name:          "cart not found",
			authenticated: true,
			stub: &stubRepository{
				deleteFunc: func(ctx context.Context, userID uint) error {
					return ErrNotFound
				},
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name:          "wrapped not found",
			authenticated: true,
			stub: &stubRepository{
				deleteFunc: func(ctx context.Context, userID uint) error {
					return fmt.Errorf("delete: %w", ErrNotFound)
				},
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name:          "database error",
			authenticated: true,
			stub: &stubRepository{
				deleteFunc: func(ctx context.Context, userID uint) error {
					return errors.New("db error")
				},
			},
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "unauthorized",
			stub:       &stubRepository{},
			wantStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewService(tt.stub, &stubProductProvider{})
			h := NewHandler(service)
			req := cartRequest(http.MethodDelete, "/cart", "", "", tt.authenticated)
			rec := httptest.NewRecorder()

			h.DeleteCart(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d; response: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
		})
	}
}
