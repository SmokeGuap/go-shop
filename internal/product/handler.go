package product

import (
	"encoding/json"
	"errors"
	"net/http"

	"go-shop/internal/helpers"
)

type ProductHandler struct {
	repo Repository
}

func NewProductHandler(repo Repository) *ProductHandler {
	return &ProductHandler{repo: repo}
}

func (h *ProductHandler) GetProducts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	products, err := h.repo.GetAll(r.Context())
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(NewProductsResponse(products))
}

func (h *ProductHandler) GetProductByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id, err := helpers.ParsePath(r, "id")
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}

	product, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			http.Error(w, "Product not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(NewProductResponse(product))

}

func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var input CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if errs := helpers.Validate(&input); len(errs) > 0 {
		helpers.WriteValidationErrors(w, errs)
		return
	}

	product := input.ToModel()
	if err := h.repo.Create(r.Context(), &product); err != nil {
		http.Error(w, "Failed to create product", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(NewProductResponse(product))
}

func (h *ProductHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id, err := helpers.ParsePath(r, "id")
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}

	var input UpdateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if errs := helpers.Validate(&input); len(errs) > 0 {
		helpers.WriteValidationErrors(w, errs)
		return
	}

	product, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			http.Error(w, "Product not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	input.Apply(&product)
	if err := h.repo.Update(r.Context(), &product); err != nil {
		http.Error(w, "Failed to update product", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(NewProductResponse(product))
}

func (h *ProductHandler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	id, err := helpers.ParsePath(r, "id")
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}

	if err := h.repo.Delete(r.Context(), id); err != nil {
		if errors.Is(err, ErrNotFound) {
			http.Error(w, "Product not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to delete product", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *ProductHandler) GetImages(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	productID, err := helpers.ParsePath(r, "id")
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}

	product, err := h.repo.GetByID(r.Context(), productID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			http.Error(w, "Product not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(NewImagesResponse(product.Images))
}

func (h *ProductHandler) CreateImage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	productID, err := helpers.ParsePath(r, "id")
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}

	var input CreateImageRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if errs := helpers.Validate(&input); len(errs) > 0 {
		helpers.WriteValidationErrors(w, errs)
		return
	}

	image := input.ToModel()
	if err := h.repo.CreateImage(r.Context(), productID, &image); err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			http.Error(w, "Product not found", http.StatusNotFound)
		default:
			http.Error(w, "Failed to create image", http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(NewImageResponse(image))
}

func (h *ProductHandler) UpdateImage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	productID, err := helpers.ParsePath(r, "id")
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}
	imageID, err := helpers.ParsePath(r, "imageID")
	if err != nil {
		http.Error(w, "Invalid image ID", http.StatusBadRequest)
		return
	}

	var input UpdateImageRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if errs := helpers.Validate(&input); len(errs) > 0 {
		helpers.WriteValidationErrors(w, errs)
		return
	}

	image, err := h.repo.GetImage(r.Context(), productID, imageID)
	if err != nil {
		if errors.Is(err, ErrImageNotFound) {
			http.Error(w, "Image not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	input.Apply(&image)
	if err := h.repo.UpdateImage(r.Context(), productID, &image); err != nil {
		switch {
		case errors.Is(err, ErrImageNotFound):
			http.Error(w, "Image not found", http.StatusNotFound)
		default:
			http.Error(w, "Failed to update image", http.StatusInternalServerError)
		}
		return
	}

	saved, err := h.repo.GetImage(r.Context(), productID, imageID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(NewImageResponse(saved))
}

func (h *ProductHandler) DeleteImage(w http.ResponseWriter, r *http.Request) {
	productID, err := helpers.ParsePath(r, "id")
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}
	imageID, err := helpers.ParsePath(r, "imageID")
	if err != nil {
		http.Error(w, "Invalid image ID", http.StatusBadRequest)
		return
	}

	if err := h.repo.DeleteImage(r.Context(), productID, imageID); err != nil {
		if errors.Is(err, ErrImageNotFound) {
			http.Error(w, "Image not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to delete image", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
