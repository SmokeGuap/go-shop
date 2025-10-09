package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"go-shop/internal/helpers"
)

func TestRequireRoleForbiddenResponse(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("next handler must not be called")
	})

	h := (&Middleware{}).RequireRole("admin")(next)
	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	req = req.WithContext(WithClaims(req.Context(), TokenClaims{UserID: 1, Role: "user"}))
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want %q", got, "application/json")
	}

	var body helpers.ErrorResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
	if body.Error.Message != helpers.MsgForbidden {
		t.Errorf("message = %q, want %q", body.Error.Message, helpers.MsgForbidden)
	}
}
