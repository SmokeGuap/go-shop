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

type Handler struct {
	repo  Repository
	files *storage.FileStorage
}

func NewHandler(repo Repository, files *storage.FileStorage) *Handler {
	return &Handler{repo: repo, files: files}
}

func (h *Handler) GetProducts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	products, err := h.repo.GetAll(r.Context())
	if err != nil {
		helpers.WriteError(w, http.StatusInternalServerError, helpers.MsgInternal)
		return
	}
	json.NewEncoder(w).Encode(NewProductsResponse(products))
}

func (h *Handler) GetProductByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id, err := helpers.ParsePath(r, "id")
	if err != nil {
		helpers.WriteError(w, http.StatusBadRequest, "invalid product ID")
		return
	}

	product, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			helpers.WriteError(w, http.StatusNotFound, "product not found")
			return
		}
		helpers.WriteError(w, http.StatusInternalServerError, helpers.MsgInternal)
		return
	}

	json.NewEncoder(w).Encode(NewProductResponse(product))

}

func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var input CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		helpers.WriteError(w, http.StatusBadRequest, helpers.MsgInvalidJSON)
		return
	}
	if errs := helpers.Validate(&input); len(errs) > 0 {
		helpers.WriteValidationErrors(w, errs)
		return
	}

	product := input.ToModel()
	if err := h.repo.Create(r.Context(), &product); err != nil {
		helpers.WriteError(w, http.StatusInternalServerError, helpers.MsgInternal)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(NewProductResponse(product))
}

func (h *Handler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id, err := helpers.ParsePath(r, "id")
	if err != nil {
		helpers.WriteError(w, http.StatusBadRequest, "invalid product ID")
		return
	}

	var input UpdateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		helpers.WriteError(w, http.StatusBadRequest, helpers.MsgInvalidJSON)
		return
	}

	if errs := helpers.Validate(&input); len(errs) > 0 {
		helpers.WriteValidationErrors(w, errs)
		return
	}

	product, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			helpers.WriteError(w, http.StatusNotFound, "product not found")
			return
		}
		helpers.WriteError(w, http.StatusInternalServerError, helpers.MsgInternal)
		return
	}

	input.Apply(&product)
	if err := h.repo.Update(r.Context(), &product); err != nil {
		helpers.WriteError(w, http.StatusInternalServerError, helpers.MsgInternal)
		return
	}

	json.NewEncoder(w).Encode(NewProductResponse(product))
}

func (h *Handler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	id, err := helpers.ParsePath(r, "id")
	if err != nil {
		helpers.WriteError(w, http.StatusBadRequest, "invalid product ID")
		return
	}

	if err := h.repo.Delete(r.Context(), id); err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			helpers.WriteError(w, http.StatusNotFound, "product not found")
		case errors.Is(err, ErrInUse):
			helpers.WriteError(w, http.StatusConflict, "product is in use")
		default:
			helpers.WriteError(w, http.StatusInternalServerError, helpers.MsgInternal)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetImages(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	productID, err := helpers.ParsePath(r, "id")
	if err != nil {
		helpers.WriteError(w, http.StatusBadRequest, "invalid product ID")
		return
	}

	product, err := h.repo.GetByID(r.Context(), productID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			helpers.WriteError(w, http.StatusNotFound, "product not found")
			return
		}
		helpers.WriteError(w, http.StatusInternalServerError, helpers.MsgInternal)
		return
	}

	json.NewEncoder(w).Encode(NewImagesResponse(product.Images))
}

func (h *Handler) CreateImage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	productID, err := helpers.ParsePath(r, "id")
	if err != nil {
		helpers.WriteError(w, http.StatusBadRequest, "invalid product ID")
		return
	}

	var input CreateImageRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		helpers.WriteError(w, http.StatusBadRequest, helpers.MsgInvalidJSON)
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
			helpers.WriteError(w, http.StatusNotFound, "product not found")
		default:
			helpers.WriteError(w, http.StatusInternalServerError, helpers.MsgInternal)
		}
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(NewImageResponse(image))
}

func (h *Handler) UploadImage(w http.ResponseWriter, r *http.Request) {
	productID, err := helpers.ParsePath(r, "id")
	if err != nil {
		helpers.WriteError(w, http.StatusBadRequest, "invalid product ID")
		return
	}

	if _, err := h.repo.GetByID(r.Context(), productID); err != nil {
		if errors.Is(err, ErrNotFound) {
			helpers.WriteError(w, http.StatusNotFound, "product not found")
			return
		}
		helpers.WriteError(w, http.StatusInternalServerError, helpers.MsgInternal)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			helpers.WriteError(w, http.StatusRequestEntityTooLarge, "file too large")
			return
		}
		helpers.WriteError(w, http.StatusBadRequest, "invalid multipart form")
		return
	}
	defer func() {
		if r.MultipartForm != nil {
			_ = r.MultipartForm.RemoveAll()
		}
	}()

	file, header, err := r.FormFile("file")
	if err != nil {
		helpers.WriteError(w, http.StatusBadRequest, "file is required")
		return
	}
	defer file.Close()
	if header.Size == 0 {
		helpers.WriteError(w, http.StatusUnprocessableEntity, "file is empty")
		return
	}

	head := make([]byte, 512)
	n, err := file.Read(head)
	if err != nil && !errors.Is(err, io.EOF) {
		helpers.WriteError(w, http.StatusBadRequest, "failed to read file")
		return
	}
	contentType := http.DetectContentType(head[:n])
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		helpers.WriteError(w, http.StatusInternalServerError, helpers.MsgInternal)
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
			helpers.WriteError(w, http.StatusUnsupportedMediaType, "unsupported image type")
			return
		}
		helpers.WriteError(w, http.StatusInternalServerError, helpers.MsgInternal)
		return
	}

	image := ProductImage{URL: url, Alt: alt, Position: position}
	if err := h.repo.CreateImage(r.Context(), productID, &image); err != nil {
		if err := h.files.Delete(url); err != nil {
			log.Printf("remove uploaded file after failed insert: %v", err)
		}
		if errors.Is(err, ErrNotFound) {
			helpers.WriteError(w, http.StatusNotFound, "product not found")
			return
		}
		helpers.WriteError(w, http.StatusInternalServerError, helpers.MsgInternal)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(NewImageResponse(image))
}

func (h *Handler) UpdateImage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	productID, err := helpers.ParsePath(r, "id")
	if err != nil {
		helpers.WriteError(w, http.StatusBadRequest, "invalid product ID")
		return
	}
	imageID, err := helpers.ParsePath(r, "imageID")
	if err != nil {
		helpers.WriteError(w, http.StatusBadRequest, "invalid image ID")
		return
	}

	var input UpdateImageRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		helpers.WriteError(w, http.StatusBadRequest, helpers.MsgInvalidJSON)
		return
	}
	if errs := helpers.Validate(&input); len(errs) > 0 {
		helpers.WriteValidationErrors(w, errs)
		return
	}

	image, err := h.repo.GetImage(r.Context(), productID, imageID)
	if err != nil {
		if errors.Is(err, ErrImageNotFound) {
			helpers.WriteError(w, http.StatusNotFound, "image not found")
			return
		}
		helpers.WriteError(w, http.StatusInternalServerError, helpers.MsgInternal)
		return
	}

	oldURL := image.URL
	input.Apply(&image)
	if err := h.repo.UpdateImage(r.Context(), productID, &image); err != nil {
		switch {
		case errors.Is(err, ErrImageNotFound):
			helpers.WriteError(w, http.StatusNotFound, "image not found")
		default:
			helpers.WriteError(w, http.StatusInternalServerError, helpers.MsgInternal)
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
		helpers.WriteError(w, http.StatusInternalServerError, helpers.MsgInternal)
		return
	}

	json.NewEncoder(w).Encode(NewImageResponse(saved))
}

func (h *Handler) DeleteImage(w http.ResponseWriter, r *http.Request) {
	productID, err := helpers.ParsePath(r, "id")
	if err != nil {
		helpers.WriteError(w, http.StatusBadRequest, "invalid product ID")
		return
	}
	imageID, err := helpers.ParsePath(r, "imageID")
	if err != nil {
		helpers.WriteError(w, http.StatusBadRequest, "invalid image ID")
		return
	}

	image, err := h.repo.GetImage(r.Context(), productID, imageID)
	if err != nil {
		if errors.Is(err, ErrImageNotFound) {
			helpers.WriteError(w, http.StatusNotFound, "image not found")
			return
		}
		helpers.WriteError(w, http.StatusInternalServerError, helpers.MsgInternal)
		return
	}

	if err := h.repo.DeleteImage(r.Context(), productID, imageID); err != nil {
		if errors.Is(err, ErrImageNotFound) {
			helpers.WriteError(w, http.StatusNotFound, "image not found")
			return
		}
		helpers.WriteError(w, http.StatusInternalServerError, helpers.MsgInternal)
		return
	}
	if err := h.files.Delete(image.URL); err != nil {
		log.Printf("remove deleted image file: %v", err)
	}

	w.WriteHeader(http.StatusNoContent)
}
