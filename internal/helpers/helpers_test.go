package helpers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestParsePath(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		set     bool
		want    int
		wantErr bool
	}{
		{name: "valid integer", value: "42", set: true, want: 42},
		{name: "negative integer", value: "-7", set: true, want: -7},
		{name: "zero", value: "0", set: true, want: 0},
		{name: "non-numeric value", value: "abc", set: true, wantErr: true},
		{name: "empty value", value: "", set: true, wantErr: true},
		{name: "missing path value", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/products/{id}", nil)
			if tt.set {
				r.SetPathValue("id", tt.value)
			}

			got, err := ParsePath(r, "id")
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParsePath() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("ParsePath() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestWriteValidationErrors(t *testing.T) {
	errs := []FieldError{
		{Field: "title", Message: "required"},
		{Field: "price", Message: "must be positive"},
	}

	w := httptest.NewRecorder()
	WriteValidationErrors(w, errs)

	res := w.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want %d", res.StatusCode, http.StatusUnprocessableEntity)
	}
	if got := res.Header.Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want %q", got, "application/json")
	}

	var body struct {
		Errors []FieldError `json:"errors"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
	if len(body.Errors) != len(errs) {
		t.Fatalf("errors count = %d, want %d", len(body.Errors), len(errs))
	}
	for i := range errs {
		if body.Errors[i] != errs[i] {
			t.Errorf("errors[%d] = %+v, want %+v", i, body.Errors[i], errs[i])
		}
	}
}
