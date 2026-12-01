package catalogue

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

// CartHandler translates HTTP requests into cart service calls.
type CartHandler struct {
	service *CartService
	auth    *Authenticator
}

func NewCartHandler(service *CartService, auth *Authenticator) *CartHandler {
	return &CartHandler{service: service, auth: auth}
}

func (h *CartHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/cart", h.auth.Require(h.getCart))
	mux.HandleFunc("POST /api/cart/items", h.auth.Require(h.addItem))
}

type addItemRequest struct {
	ArticleID int `json:"articleId"`
	Quantity  int `json:"quantity"`
}

func (h *CartHandler) getCart(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		http.Error(w, "missing or invalid token", http.StatusUnauthorized)
		return
	}

	cart, err := h.service.fetchCart(r.Context(), userID)
	if err != nil {
		log.Printf("get cart: %v", err)
		http.Error(w, "failed to fetch cart", http.StatusInternalServerError)
		return
	}
	writeJSON(w, cart)
}

func (h *CartHandler) addItem(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		http.Error(w, "missing or invalid token", http.StatusUnauthorized)
		return
	}

	var req addItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ArticleID < 1 {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	if req.Quantity == 0 {
		req.Quantity = 1 // adding without a quantity adds one piece
	}

	cart, err := h.service.addItem(r.Context(), userID, req.ArticleID, req.Quantity)
	switch {
	case errors.Is(err, errInvalidQuantity):
		http.Error(w, "invalid quantity", http.StatusBadRequest)
	case errors.Is(err, errArticleNotFound):
		http.Error(w, "article not found", http.StatusNotFound)
	case errors.Is(err, errArticleUnavailable):
		http.Error(w, "article is not available", http.StatusConflict)
	case errors.Is(err, errStockExceeded):
		http.Error(w, "requested quantity exceeds available stock", http.StatusConflict)
	case err != nil:
		log.Printf("add item to cart: %v", err)
		http.Error(w, "failed to add item to cart", http.StatusInternalServerError)
	default:
		writeJSON(w, cart)
	}
}
