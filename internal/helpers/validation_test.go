package helpers

import "testing"

type validateUser struct {
	Name  string `json:"name" validate:"required"`
	Email string `json:"email" validate:"required,email"`
	Age   int    `json:"age" validate:"gte=1"`
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name       string
		input      any
		wantFields []string
	}{
		{
			name:  "valid struct",
			input: validateUser{Name: "Alice", Email: "alice@example.com", Age: 20},
		},
		{
			name:       "invalid struct uses json tags as field names",
			input:      validateUser{},
			wantFields: []string{"name", "email", "age"},
		},
		{
			name:       "pointer to invalid struct",
			input:      &validateUser{Name: "Alice", Email: "not-an-email", Age: 0},
			wantFields: []string{"email", "age"},
		},
		{
			name:       "non-struct input",
			input:      "not a struct",
			wantFields: []string{"body"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := Validate(tt.input)
			if len(errs) != len(tt.wantFields) {
				t.Fatalf("errors = %+v, want %d error(s)", errs, len(tt.wantFields))
			}

			got := make(map[string]string, len(errs))
			for _, e := range errs {
				got[e.Field] = e.Message
			}
			for _, field := range tt.wantFields {
				msg, ok := got[field]
				if !ok {
					t.Errorf("missing error for field %q in %+v", field, errs)
					continue
				}
				if msg == "" {
					t.Errorf("empty message for field %q", field)
				}
			}
		})
	}
}
