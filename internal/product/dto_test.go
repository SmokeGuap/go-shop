package product

import (
	"encoding/json"
	"testing"

	"go-shop/internal/category"

	"gorm.io/gorm"
)

func TestNewProductResponseCategory(t *testing.T) {
	t.Run("category is included when preloaded", func(t *testing.T) {
		p := Product{
			Model:      gorm.Model{ID: 1},
			CategoryID: 7,
			Category: &category.Category{
				Model: gorm.Model{ID: 7},
				Name:  "Electronics",
			},
		}

		var body map[string]any
		decodeProductResponse(t, p, &body)

		cat, ok := body["category"].(map[string]any)
		if !ok {
			t.Fatalf("category = %#v, want object", body["category"])
		}
		if cat["name"] != "Electronics" {
			t.Errorf("category name = %#v, want %q", cat["name"], "Electronics")
		}
	})

	t.Run("category is omitted when missing", func(t *testing.T) {
		p := Product{
			Model:      gorm.Model{ID: 1},
			CategoryID: 7,
		}

		var body map[string]any
		decodeProductResponse(t, p, &body)

		if _, ok := body["category"]; ok {
			t.Errorf("category must be omitted, got %#v", body["category"])
		}
	})
}

func decodeProductResponse(t *testing.T, p Product, dst any) {
	t.Helper()

	raw, err := json.Marshal(NewProductResponse(p))
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
}
