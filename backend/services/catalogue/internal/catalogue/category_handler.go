package catalogue

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"sevenpay/backend/libs/auth"
)

// A category request is tiny, so a larger body is refused.
const maxCategoryBodyBytes = 16 << 10

// CategoryHandler translates HTTP requests into category service calls.
type CategoryHandler struct {
	service *CategoryService
	tokens  *auth.Tokens
}

func NewCategoryHandler(service *CategoryService, tokens *auth.Tokens) *CategoryHandler {
	return &CategoryHandler{service: service, tokens: tokens}
}

func (h *CategoryHandler) RegisterRoutes(mux *http.ServeMux) {
	signedIn := h.tokens.Require
	admin := h.tokens.RequireRole(auth.RoleAdmin)

	// Any signed-in user can read categories, only an administrator can change them.
	mux.Handle("GET /api/categories", signedIn(http.HandlerFunc(h.listCategories)))
	mux.Handle("GET /api/categories/{id}", signedIn(http.HandlerFunc(h.getCategory)))
	mux.Handle("POST /api/categories", admin(http.HandlerFunc(h.createCategory)))
	mux.Handle("PUT /api/categories/{id}", admin(http.HandlerFunc(h.updateCategory)))
	mux.Handle("DELETE /api/categories/{id}", admin(http.HandlerFunc(h.deleteCategory)))
}

type categoryRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (h *CategoryHandler) listCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := h.service.fetchAll(r.Context())
	if err != nil {
		log.Printf("list categories request: %v", err)
		writeCategoryError(w, http.StatusInternalServerError, "failed to load categories")
		return
	}
	writeCategoryJSON(w, http.StatusOK, categories)
}

func (h *CategoryHandler) getCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := categoryID(w, r)
	if !ok {
		return
	}

	category, err := h.service.fetchByID(r.Context(), id)
	switch {
	case errors.Is(err, errCategoryNotFound):
		writeCategoryError(w, http.StatusNotFound, "category_not_found")
	case err != nil:
		log.Printf("get category request: %v", err)
		writeCategoryError(w, http.StatusInternalServerError, "failed to load category")
	default:
		writeCategoryJSON(w, http.StatusOK, category)
	}
}

func (h *CategoryHandler) createCategory(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeCategory(w, r)
	if !ok {
		return
	}

	category, err := h.service.create(r.Context(), req.Name, req.Description)

	var fieldErr *fieldError

	switch {
	case errors.As(err, &fieldErr):
		writeCategoryJSON(w, http.StatusBadRequest, fieldErr)
	case errors.Is(err, errCategoryNameTaken):
		writeCategoryJSON(w, http.StatusConflict, &fieldError{
			Field: "name",
			Code:  "name_taken",
		})
	case err != nil:
		log.Printf("create category request: %v", err)
		writeCategoryError(w, http.StatusInternalServerError, "failed to create category")
	default:
		writeCategoryJSON(w, http.StatusCreated, category)
	}
}

func (h *CategoryHandler) updateCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := categoryID(w, r)
	if !ok {
		return
	}

	req, ok := decodeCategory(w, r)
	if !ok {
		return
	}

	category, err := h.service.update(r.Context(), id, req.Name, req.Description)

	var fieldErr *fieldError

	switch {
	case errors.As(err, &fieldErr):
		writeCategoryJSON(w, http.StatusBadRequest, fieldErr)
	case errors.Is(err, errCategoryNameTaken):
		writeCategoryJSON(w, http.StatusConflict, &fieldError{
			Field: "name",
			Code:  "name_taken",
		})
	case errors.Is(err, errCategoryNotFound):
		writeCategoryError(w, http.StatusNotFound, "category_not_found")
	case err != nil:
		log.Printf("update category request: %v", err)
		writeCategoryError(w, http.StatusInternalServerError, "failed to update category")
	default:
		writeCategoryJSON(w, http.StatusOK, category)
	}
}

func (h *CategoryHandler) deleteCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := categoryID(w, r)
	if !ok {
		return
	}

	err := h.service.remove(r.Context(), id)
	switch {
	case errors.Is(err, errCategoryNotFound):
		writeCategoryError(w, http.StatusNotFound, "category_not_found")
	case errors.Is(err, errCategoryInUse):
		writeCategoryError(w, http.StatusConflict, "category_in_use")
	case err != nil:
		log.Printf("delete category request: %v", err)
		writeCategoryError(w, http.StatusInternalServerError, "failed to delete category")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func categoryID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		writeCategoryError(w, http.StatusBadRequest, "invalid category id")
		return 0, false
	}
	return id, true
}

func decodeCategory(w http.ResponseWriter, r *http.Request) (categoryRequest, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxCategoryBodyBytes)

	var req categoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeCategoryError(w, http.StatusBadRequest, "invalid request body")
		return categoryRequest{}, false
	}
	return req, true
}

func writeCategoryJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode response: %v", err)
	}
}

func writeCategoryError(w http.ResponseWriter, status int, message string) {
	writeCategoryJSON(w, status, map[string]string{"error": message})
}
