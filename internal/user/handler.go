package user

import (
	"encoding/json"
	"errors"
	"net/http"

	"go-shop/internal/auth"
	"go-shop/internal/helpers"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var input RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		helpers.WriteError(w, http.StatusBadRequest, helpers.MsgInvalidJSON)
		return
	}
	if errs := helpers.Validate(&input); len(errs) > 0 {
		helpers.WriteValidationErrors(w, errs)
		return
	}

	response, err := h.service.Register(r.Context(), input)
	if err != nil {
		if errors.Is(err, ErrEmailTaken) {
			helpers.WriteError(w, http.StatusConflict, "email already taken")
			return
		}
		helpers.WriteError(w, http.StatusInternalServerError, helpers.MsgInternal)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var input LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		helpers.WriteError(w, http.StatusBadRequest, helpers.MsgInvalidJSON)
		return
	}
	if errs := helpers.Validate(&input); len(errs) > 0 {
		helpers.WriteValidationErrors(w, errs)
		return
	}

	response, err := h.service.Login(r.Context(), input)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) || errors.Is(err, ErrNotFound) {
			helpers.WriteError(w, http.StatusUnauthorized, "invalid email or password")
			return
		}
		helpers.WriteError(w, http.StatusInternalServerError, helpers.MsgInternal)
		return
	}

	json.NewEncoder(w).Encode(response)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	tokenClaims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		helpers.WriteError(w, http.StatusUnauthorized, helpers.MsgUnauthorized)
		return
	}

	userID := tokenClaims.UserID
	response, err := h.service.GetByID(r.Context(), userID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			helpers.WriteError(w, http.StatusUnauthorized, "user not found")
			return
		}
		helpers.WriteError(w, http.StatusInternalServerError, helpers.MsgInternal)
		return
	}

	json.NewEncoder(w).Encode(response)
}
