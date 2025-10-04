package helpers

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func ParsePath(r *http.Request, name string) (int, error) {
	return strconv.Atoi(r.PathValue(name))
}

func WriteValidationErrors(w http.ResponseWriter, errs []FieldError) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnprocessableEntity)
	json.NewEncoder(w).Encode(map[string]any{"errors": errs})
}
