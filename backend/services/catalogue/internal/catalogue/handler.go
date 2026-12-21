package catalogue

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	defaultLimit    = 10
	maxLimit        = 100
	maxSearchLength = 100
)

// Handler translates HTTP requests into service calls.
type Handler struct {
	service *ArticleService
}

func NewHandler(service *ArticleService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/articles", h.listArticles)
	mux.HandleFunc("GET /api/articles/{id}", h.getArticle)
}

func (h *Handler) listArticles(w http.ResponseWriter, r *http.Request) {
	limit, err := queryInt(r, "limit", defaultLimit)
	if err != nil || limit < 1 {
		http.Error(w, "invalid limit", http.StatusBadRequest)
		return
	}
	if limit > maxLimit {
		limit = maxLimit
	}

	offset, err := queryInt(r, "offset", 0)
	if err != nil || offset < 0 {
		http.Error(w, "invalid offset", http.StatusBadRequest)
		return
	}

	search := strings.TrimSpace(r.URL.Query().Get("q"))
	if utf8.RuneCountInString(search) > maxSearchLength {
		http.Error(w, "search term is too long", http.StatusBadRequest)
		return
	}

	categoryID, err := queryOptional(r, "categoryId", strconv.Atoi)
	if err != nil || (categoryID != nil && *categoryID < 1) {
		http.Error(w, "invalid categoryId", http.StatusBadRequest)
		return
	}

	minPrice, err := queryOptional(r, "minPrice", parseInt64)
	if err != nil || (minPrice != nil && *minPrice < 0) {
		http.Error(w, "invalid minPrice", http.StatusBadRequest)
		return
	}

	maxPrice, err := queryOptional(r, "maxPrice", parseInt64)
	if err != nil || (maxPrice != nil && *maxPrice < 0) {
		http.Error(w, "invalid maxPrice", http.StatusBadRequest)
		return
	}
	if minPrice != nil && maxPrice != nil && *minPrice > *maxPrice {
		http.Error(w, "minPrice is greater than maxPrice", http.StatusBadRequest)
		return
	}

	inStock, err := queryOptional(r, "inStock", strconv.ParseBool)
	if err != nil {
		http.Error(w, "invalid inStock", http.StatusBadRequest)
		return
	}

	filter := ArticleFilter{
		Search:     search,
		CategoryID: categoryID,
		MinPrice:   minPrice,
		MaxPrice:   maxPrice,
		InStock:    inStock,
	}
	articles, err := h.service.fetchAll(r.Context(), filter, limit, offset)
	if err != nil {
		log.Printf("list articles: %v", err)
		http.Error(w, "failed to fetch articles", http.StatusInternalServerError)
		return
	}

	writeJSONWithStatus(w, http.StatusOK, articles)
}

func (h *Handler) getArticle(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		http.Error(w, "invalid article id", http.StatusBadRequest)
		return
	}

	article, err := h.service.fetchByID(r.Context(), id)
	if errors.Is(err, errArticleNotFound) {
		http.Error(w, "article not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("get article %d: %v", id, err)
		http.Error(w, "failed to fetch article", http.StatusInternalServerError)
		return
	}

	writeJSONWithStatus(w, http.StatusOK, article)
}

func queryInt(r *http.Request, name string, fallback int) (int, error) {
	value := r.URL.Query().Get(name)
	if value == "" {
		return fallback, nil
	}
	return strconv.Atoi(value)
}

// queryOptional parses the query parameter name, or returns nil when it is missing.
func queryOptional[T any](r *http.Request, name string, parse func(string) (T, error)) (*T, error) {
	value := r.URL.Query().Get(name)
	if value == "" {
		return nil, nil
	}
	v, err := parse(value)
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func parseInt64(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}

func (h *Handler) decreaseStock(w http.ResponseWriter, r *http.Request) {
	var request StockUpdateRequest
	r.Body = http.MaxBytesReader(w, r.Body, 8192)

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	err := h.service.decreaseStock(r.Context(), request)
	if errors.Is(err, errInvalidStockUpdate) {
		http.Error(w, "invalid stock update request", http.StatusBadRequest)
		return
	}
	if errors.Is(err, errStockUpdateFailed) {
		http.Error(w, "article not found or insufficient stock", http.StatusConflict)
		return
	}
	if err != nil {
		log.Printf("decrease stock: %v", err)
		http.Error(w, "failed to update stock", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) RegisterInternalRoutes(mux *http.ServeMux, secret string) {
	mux.HandleFunc("POST /internal/articles/stock/decrease", func(w http.ResponseWriter, r *http.Request) {
		if secret == "" || subtle.ConstantTimeCompare(
			[]byte(r.Header.Get("X-Internal-Secret")),
			[]byte(secret),
		) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		h.decreaseStock(w, r)
	})
}
