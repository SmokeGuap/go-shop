package category

import (
	"encoding/json"
	"errors"
	"net/http"

	"go-shop/internal/helpers"
)

type Handler struct {
	repo Repository
}

func NewHandler(repo Repository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) GetCategories(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	categories, err := h.repo.GetAll(r.Context())
	if err != nil {
		helpers.WriteError(w, http.StatusInternalServerError, helpers.MsgInternal)
		return
	}
	json.NewEncoder(w).Encode(NewCategoriesResponse(categories))
}

func (h *Handler) GetCategoryByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id, err := helpers.ParsePath(r, "id")
	if err != nil {
		helpers.WriteError(w, http.StatusBadRequest, "invalid category ID")
		return
	}

	category, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			helpers.WriteError(w, http.StatusNotFound, "category not found")
			return
		}
		helpers.WriteError(w, http.StatusInternalServerError, helpers.MsgInternal)
		return
	}

	json.NewEncoder(w).Encode(NewCategoryResponse(category))
}

func (h *Handler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var input CreateCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		helpers.WriteError(w, http.StatusBadRequest, helpers.MsgInvalidJSON)
		return
	}

	if errs := helpers.Validate(&input); len(errs) > 0 {
		helpers.WriteValidationErrors(w, errs)
		return
	}

	category := input.ToModel()
	if err := h.repo.Create(r.Context(), &category); err != nil {
		helpers.WriteError(w, http.StatusInternalServerError, helpers.MsgInternal)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(NewCategoryResponse(category))
}

func (h *Handler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id, err := helpers.ParsePath(r, "id")
	if err != nil {
		helpers.WriteError(w, http.StatusBadRequest, "invalid category ID")
		return
	}

	var input UpdateCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		helpers.WriteError(w, http.StatusBadRequest, helpers.MsgInvalidJSON)
		return
	}

	if errs := helpers.Validate(&input); len(errs) > 0 {
		helpers.WriteValidationErrors(w, errs)
		return
	}

	category, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			helpers.WriteError(w, http.StatusNotFound, "category not found")
			return
		}
		helpers.WriteError(w, http.StatusInternalServerError, helpers.MsgInternal)
		return
	}

	input.Apply(&category)
	if err := h.repo.Update(r.Context(), &category); err != nil {
		helpers.WriteError(w, http.StatusInternalServerError, helpers.MsgInternal)
		return
	}

	json.NewEncoder(w).Encode(NewCategoryResponse(category))
}

func (h *Handler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	id, err := helpers.ParsePath(r, "id")
	if err != nil {
		helpers.WriteError(w, http.StatusBadRequest, "invalid category ID")
		return
	}

	if err := h.repo.Delete(r.Context(), id); err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			helpers.WriteError(w, http.StatusNotFound, "category not found")
		case errors.Is(err, ErrInUse):
			helpers.WriteError(w, http.StatusConflict, "category is in use")
		default:
			helpers.WriteError(w, http.StatusInternalServerError, helpers.MsgInternal)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
