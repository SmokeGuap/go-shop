package cart

import (
	"encoding/json"
	"errors"
	"net/http"

	"go-shop/internal/auth"
	"go-shop/internal/helpers"
	"go-shop/internal/product"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetCart(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}

	response, err := h.service.Get(r.Context(), userID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) CreateCart(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}

	response, created, err := h.service.Create(r.Context(), userID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	if created {
		w.WriteHeader(http.StatusCreated)
	}
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) AddItem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}

	var input AddItemRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if errs := helpers.Validate(&input); len(errs) > 0 {
		helpers.WriteValidationErrors(w, errs)
		return
	}

	response, err := h.service.AddItem(r.Context(), userID, input)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) UpdateItem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}

	itemID, err := helpers.ParsePath(r, "id")
	if err != nil || itemID <= 0 {
		http.Error(w, "Invalid item ID", http.StatusBadRequest)
		return
	}

	var input UpdateItemRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	if errs := helpers.Validate(&input); len(errs) > 0 {
		helpers.WriteValidationErrors(w, errs)
		return
	}

	response, err := h.service.UpdateItem(r.Context(), userID, uint(itemID), *input.Count)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) RemoveItem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}

	itemID, err := helpers.ParsePath(r, "id")
	if err != nil || itemID <= 0 {
		http.Error(w, "Invalid item ID", http.StatusBadRequest)
		return
	}

	response, err := h.service.RemoveItem(r.Context(), userID, uint(itemID))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) DeleteCart(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(w, r)
	if !ok {
		return
	}

	if err := h.service.Delete(r.Context(), userID); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func userIDFromContext(w http.ResponseWriter, r *http.Request) (uint, bool) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok || claims.UserID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return 0, false
	}
	return claims.UserID, true
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound),
		errors.Is(err, ErrItemNotFound),
		errors.Is(err, ErrProductNotFound),
		errors.Is(err, product.ErrNotFound):
		http.Error(w, "Not found", http.StatusNotFound)
	case errors.Is(err, ErrInsufficientStock):
		http.Error(w, "Insufficient stock", http.StatusConflict)
	default:
		http.Error(w, "Database error", http.StatusInternalServerError)
	}
}
