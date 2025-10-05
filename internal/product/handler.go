package product

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"

	"go-shop/internal/helpers"
	"go-shop/internal/storage"
)

const maxUploadBytes int64 = 10 << 20

type ProductHandler struct {
	repo  Repository
	files *storage.FileStorage
}

func NewProductHandler(repo Repository, files *storage.FileStorage) *ProductHandler {
	return &ProductHandler{repo: repo, files: files}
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

func (h *ProductHandler) UploadImage(w http.ResponseWriter, r *http.Request) {
	productID, err := helpers.ParsePath(r, "id")
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}

	raw := strings.TrimSpace(r.FormValue("position"))
	if raw == "" {
		http.Error(w, "Invalid position", http.StatusBadRequest)
		return
	}

	if _, err := h.repo.GetByID(r.Context(), productID); err != nil {
		if errors.Is(err, ErrNotFound) {
			http.Error(w, "Product not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			http.Error(w, "File too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "Invalid multipart form", http.StatusBadRequest)
		return
	}
	defer func() {
		if r.MultipartForm != nil {
			_ = r.MultipartForm.RemoveAll()
		}
	}()

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "File is required", http.StatusBadRequest)
		return
	}
	defer file.Close()
	if header.Size == 0 {
		http.Error(w, "File is empty", http.StatusUnprocessableEntity)
		return
	}

	head := make([]byte, 512)
	n, err := file.Read(head)
	if err != nil && !errors.Is(err, io.EOF) {
		http.Error(w, "Failed to read file", http.StatusBadRequest)
		return
	}
	contentType := http.DetectContentType(head[:n])
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		http.Error(w, "Failed to read file", http.StatusInternalServerError)
		return
	}

	alt := r.FormValue("alt")
	if len(alt) > 255 {
		helpers.WriteValidationErrors(w, []helpers.FieldError{{Field: "alt", Message: "must be at most 255 characters"}})
		return
	}

	position := 0
	if raw := strings.TrimSpace(r.FormValue("position")); raw != "" {
		position, err = strconv.Atoi(raw)
		if err != nil || position < 0 {
			helpers.WriteValidationErrors(w, []helpers.FieldError{{Field: "position", Message: "must be a non-negative integer"}})
			return
		}
	}

	url, err := h.files.Save(file, contentType)
	if err != nil {
		if errors.Is(err, storage.ErrUnsupportedType) {
			http.Error(w, "Unsupported image type", http.StatusUnsupportedMediaType)
			return
		}
		http.Error(w, "Failed to save file", http.StatusInternalServerError)
		return
	}

	image := ProductImage{URL: url, Alt: alt, Position: position}
	if err := h.repo.CreateImage(r.Context(), productID, &image); err != nil {
		if err := h.files.Delete(url); err != nil {
			log.Printf("remove uploaded file after failed insert: %v", err)
		}
		if errors.Is(err, ErrNotFound) {
			http.Error(w, "Product not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to create image", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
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

	oldURL := image.URL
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
	if image.URL != oldURL {
		if err := h.files.Delete(oldURL); err != nil {
			log.Printf("remove replaced image file: %v", err)
		}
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

	image, err := h.repo.GetImage(r.Context(), productID, imageID)
	if err != nil {
		if errors.Is(err, ErrImageNotFound) {
			http.Error(w, "Image not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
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
	if err := h.files.Delete(image.URL); err != nil {
		log.Printf("remove deleted image file: %v", err)
	}

	w.WriteHeader(http.StatusNoContent)
}
