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
		helpers.WriteError(w, http.StatusBadRequest, helpers.MsgInvalidJSON)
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
		helpers.WriteError(w, http.StatusBadRequest, "invalid item ID")
		return
	}

	var input UpdateItemRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		helpers.WriteError(w, http.StatusBadRequest, helpers.MsgInvalidJSON)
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
		helpers.WriteError(w, http.StatusBadRequest, "invalid item ID")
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
		helpers.WriteError(w, http.StatusUnauthorized, helpers.MsgUnauthorized)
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
		helpers.WriteError(w, http.StatusNotFound, helpers.MsgNotFound)
	case errors.Is(err, ErrInsufficientStock):
		helpers.WriteError(w, http.StatusConflict, "insufficient stock")
	default:
		helpers.WriteError(w, http.StatusInternalServerError, helpers.MsgInternal)
	}
}
