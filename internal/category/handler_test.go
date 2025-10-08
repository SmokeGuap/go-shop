package category

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"gorm.io/gorm"
)

type stubRepository struct {
	getAllFunc  func(ctx context.Context) ([]Category, error)
	getByIDFunc func(ctx context.Context, id int) (Category, error)
	createFunc  func(ctx context.Context, c *Category) error
	updateFunc  func(ctx context.Context, c *Category) error
	deleteFunc  func(ctx context.Context, id int) error
}

func (s *stubRepository) GetAll(ctx context.Context) ([]Category, error) {
	if s.getAllFunc != nil {
		return s.getAllFunc(ctx)
	}
	return nil, nil
}

func (s *stubRepository) GetByID(ctx context.Context, id int) (Category, error) {
	if s.getByIDFunc != nil {
		return s.getByIDFunc(ctx, id)
	}
	return Category{}, nil
}

func (s *stubRepository) Create(ctx context.Context, c *Category) error {
	if s.createFunc != nil {
		return s.createFunc(ctx, c)
	}
	return nil
}

func (s *stubRepository) Update(ctx context.Context, c *Category) error {
	if s.updateFunc != nil {
		return s.updateFunc(ctx, c)
	}
	return nil
}

func (s *stubRepository) Delete(ctx context.Context, id int) error {
	if s.deleteFunc != nil {
		return s.deleteFunc(ctx, id)
	}
	return nil
}

func testCategory(id uint) Category {
	return Category{Model: gorm.Model{ID: id}, Name: "Electronics"}
}

func TestCategoryHandler_GetCategories(t *testing.T) {
	tests := []struct {
		name       string
		stub       *stubRepository
		wantStatus int
		wantCount  int
	}{
		{
			name: "successfully gets category list",
			stub: &stubRepository{
				getAllFunc: func(ctx context.Context) ([]Category, error) {
					return []Category{testCategory(1), testCategory(2)}, nil
				},
			},
			wantStatus: http.StatusOK,
			wantCount:  2,
		},
		{
			name: "empty category list",
			stub: &stubRepository{
				getAllFunc: func(ctx context.Context) ([]Category, error) {
					return nil, nil
				},
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "database error",
			stub: &stubRepository{
				getAllFunc: func(ctx context.Context) ([]Category, error) {
					return nil, errors.New("db error")
				},
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewCategoryHandler(tt.stub)
			req := httptest.NewRequest(http.MethodGet, "/categories", nil)
			rec := httptest.NewRecorder()

			h.GetCategories(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d; response: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if tt.wantStatus != http.StatusOK {
				return
			}
			var body []CategoryResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if len(body) != tt.wantCount {
				t.Errorf("category count = %d, want %d", len(body), tt.wantCount)
			}
		})
	}
}

func TestCategoryHandler_GetCategoryByID(t *testing.T) {
	tests := []struct {
		name       string
		pathID     string
		stub       *stubRepository
		wantStatus int
	}{
		{
			name:   "category found",
			pathID: "1",
			stub: &stubRepository{
				getByIDFunc: func(ctx context.Context, id int) (Category, error) {
					return testCategory(uint(id)), nil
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
			name:   "category not found",
			pathID: "9",
			stub: &stubRepository{
				getByIDFunc: func(ctx context.Context, id int) (Category, error) {
					return Category{}, ErrNotFound
				},
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name:   "wrapped not found",
			pathID: "9",
			stub: &stubRepository{
				getByIDFunc: func(ctx context.Context, id int) (Category, error) {
					return Category{}, fmt.Errorf("query: %w", ErrNotFound)
				},
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name:   "database error",
			pathID: "1",
			stub: &stubRepository{
				getByIDFunc: func(ctx context.Context, id int) (Category, error) {
					return Category{}, errors.New("db error")
				},
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewCategoryHandler(tt.stub)
			req := httptest.NewRequest(http.MethodGet, "/categories/"+tt.pathID, nil)
			req.SetPathValue("id", tt.pathID)
			rec := httptest.NewRecorder()

			h.GetCategoryByID(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d; response: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if tt.wantStatus == http.StatusOK {
				var body CategoryResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
					t.Fatalf("decode response: %v", err)
				}
				if body.ID != 1 || body.Name != "Electronics" {
					t.Errorf("response = %+v, want category 1", body)
				}
			}
		})
	}
}

func TestCategoryHandler_CreateCategory(t *testing.T) {
	validBody := `{"name":"Electronics"}`

	tests := []struct {
		name       string
		body       string
		stub       *stubRepository
		wantStatus int
	}{
		{
			name: "successfully creates category",
			body: validBody,
			stub: &stubRepository{
				createFunc: func(ctx context.Context, c *Category) error {
					c.ID = 5
					return nil
				},
			},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "invalid JSON",
			body:       `{"name":`,
			stub:       &stubRepository{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "validation error",
			body:       `{"name":""}`,
			stub:       &stubRepository{},
			wantStatus: http.StatusUnprocessableEntity,
		},
		{
			name: "database error",
			body: validBody,
			stub: &stubRepository{
				createFunc: func(ctx context.Context, c *Category) error {
					return errors.New("insert failed")
				},
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewCategoryHandler(tt.stub)
			req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			h.CreateCategory(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d; response: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if tt.wantStatus == http.StatusCreated {
				var body CategoryResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
					t.Fatalf("decode response: %v", err)
				}
				if body.ID != 5 || body.Name != "Electronics" {
					t.Errorf("response = %+v, want created category", body)
				}
			}
		})
	}
}

func TestCategoryHandler_UpdateCategory(t *testing.T) {
	validBody := `{"name":"Updated Name"}`

	tests := []struct {
		name       string
		pathID     string
		body       string
		stub       *stubRepository
		wantStatus int
	}{
		{
			name:   "successfully updates category",
			pathID: "1",
			body:   validBody,
			stub: &stubRepository{
				getByIDFunc: func(ctx context.Context, id int) (Category, error) {
					return testCategory(uint(id)), nil
				},
				updateFunc: func(ctx context.Context, c *Category) error {
					if c.Name != "Updated Name" {
						return errors.New("changes were not applied to the model")
					}
					return nil
				},
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "invalid ID",
			pathID:     "invalid",
			body:       validBody,
			stub:       &stubRepository{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid JSON",
			pathID:     "1",
			body:       `{"name":`,
			stub:       &stubRepository{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "validation error",
			pathID:     "1",
			body:       `{"name":""}`,
			stub:       &stubRepository{},
			wantStatus: http.StatusUnprocessableEntity,
		},
		{
			name:   "category not found",
			pathID: "9",
			body:   validBody,
			stub: &stubRepository{
				getByIDFunc: func(ctx context.Context, id int) (Category, error) {
					return Category{}, ErrNotFound
				},
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name:   "get error",
			pathID: "1",
			body:   validBody,
			stub: &stubRepository{
				getByIDFunc: func(ctx context.Context, id int) (Category, error) {
					return Category{}, errors.New("db error")
				},
			},
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:   "update error",
			pathID: "1",
			body:   validBody,
			stub: &stubRepository{
				getByIDFunc: func(ctx context.Context, id int) (Category, error) {
					return testCategory(uint(id)), nil
				},
				updateFunc: func(ctx context.Context, c *Category) error {
					return errors.New("update failed")
				},
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewCategoryHandler(tt.stub)
			req := httptest.NewRequest(http.MethodPut, "/categories/"+tt.pathID, bytes.NewBufferString(tt.body))
			req.SetPathValue("id", tt.pathID)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			h.UpdateCategory(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d; response: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if tt.wantStatus == http.StatusOK {
				var body CategoryResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
					t.Fatalf("decode response: %v", err)
				}
				if body.Name != "Updated Name" {
					t.Errorf("name = %q, want Updated Name", body.Name)
				}
			}
		})
	}
}

func TestCategoryHandler_DeleteCategory(t *testing.T) {
	tests := []struct {
		name       string
		pathID     string
		stub       *stubRepository
		wantStatus int
	}{
		{name: "successfully deletes category", pathID: "1", stub: &stubRepository{}, wantStatus: http.StatusNoContent},
		{name: "invalid ID", pathID: "invalid", stub: &stubRepository{}, wantStatus: http.StatusBadRequest},
		{
			name:   "category not found",
			pathID: "9",
			stub: &stubRepository{
				deleteFunc: func(ctx context.Context, id int) error {
					return ErrNotFound
				},
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name:   "category is in use",
			pathID: "1",
			stub: &stubRepository{
				deleteFunc: func(ctx context.Context, id int) error {
					return ErrInUse
				},
			},
			wantStatus: http.StatusConflict,
		},
		{
			name:   "database error",
			pathID: "1",
			stub: &stubRepository{
				deleteFunc: func(ctx context.Context, id int) error {
					return errors.New("delete failed")
				},
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewCategoryHandler(tt.stub)
			req := httptest.NewRequest(http.MethodDelete, "/categories/"+tt.pathID, nil)
			req.SetPathValue("id", tt.pathID)
			rec := httptest.NewRecorder()

			h.DeleteCategory(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d; response: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
		})
	}
}
