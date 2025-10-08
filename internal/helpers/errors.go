package helpers

import (
	"encoding/json"
	"net/http"
)

const (
	MsgInvalidJSON      = "invalid JSON"
	MsgUnauthorized     = "unauthorized"
	MsgForbidden        = "forbidden"
	MsgNotFound         = "not found"
	MsgInternal         = "internal server error"
	MsgValidationFailed = "validation failed"
)

type ErrorResponse struct {
	Error ErrorDetails `json:"error"`
}

type ErrorDetails struct {
	Message string       `json:"message"`
	Fields  []FieldError `json:"fields,omitempty"`
}

func WriteError(w http.ResponseWriter, status int, message string) {
	writeError(w, status, ErrorDetails{Message: message})
}

func WriteValidationErrors(w http.ResponseWriter, errs []FieldError) {
	writeError(w, http.StatusUnprocessableEntity, ErrorDetails{
		Message: MsgValidationFailed,
		Fields:  errs,
	})
}

func writeError(w http.ResponseWriter, status int, details ErrorDetails) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(ErrorResponse{Error: details})
}
