package catalogue

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"sevenpay/backend/libs/auth"
)

// CartHandler translates HTTP requests into cart service calls.
type CartHandler struct {
	service *CartService
	tokens  *auth.Tokens
}

func NewCartHandler(service *CartService, tokens *auth.Tokens) *CartHandler {
	return &CartHandler{service: service, tokens: tokens}
}

func (h *CartHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/cart", h.tokens.Require(http.HandlerFunc(h.getCart)))
	mux.Handle("POST /api/cart/items", h.tokens.Require(http.HandlerFunc(h.addItem)))
	mux.Handle("DELETE /api/cart/items/{articleId}", h.tokens.Require(http.HandlerFunc(h.removeItem)))
	mux.Handle("DELETE /api/cart", h.tokens.Require(http.HandlerFunc(h.clearCart)))
	mux.Handle("PUT /api/cart/items/{articleId}", h.tokens.Require(http.HandlerFunc(h.updateItem)))
	mux.Handle("POST /api/cart/confirm", h.tokens.Require(http.HandlerFunc(h.confirmCart)))
}

type addItemRequest struct {
	ArticleID int `json:"articleId"`
	Quantity  int `json:"quantity"`
}

type confirmErrorResponse struct {
	Error string          `json:"error"`
	Items []StockShortage `json:"items,omitempty"`
}

func (h *CartHandler) getCart(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "missing or invalid token", http.StatusUnauthorized)
		return
	}

	cart, err := h.service.fetchCart(r.Context(), user.ID)
	if err != nil {
		log.Printf("get cart: %v", err)
		http.Error(w, "failed to fetch cart", http.StatusInternalServerError)
		return
	}
	writeJSONWithStatus(w, http.StatusOK, cart)
}

func (h *CartHandler) addItem(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.UserFromContext(r.Context())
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

	cart, err := h.service.addItem(r.Context(), user.ID, req.ArticleID, req.Quantity)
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
		writeJSONWithStatus(w, http.StatusOK, cart)
	}
}

func (h *CartHandler) removeItem(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "missing or invalid token", http.StatusUnauthorized)
		return
	}

	articleID, err := strconv.Atoi(r.PathValue("articleId"))
	if err != nil || articleID < 1 {
		http.Error(w, "invalid article id", http.StatusBadRequest)
		return
	}

	cart, err := h.service.removeItem(r.Context(), user.ID, articleID)
	switch {
	case errors.Is(err, errInvalidQuantity):
		http.Error(w, "invalid quantity", http.StatusBadRequest)
	case errors.Is(err, errCartItemNotFound):
		http.Error(w, "item is not in the cart", http.StatusNotFound)
	case err != nil:
		log.Printf("remove item from cart: %v", err)
		http.Error(w, "failed to remove item from cart", http.StatusInternalServerError)
	default:
		writeJSONWithStatus(w, http.StatusOK, cart)
	}
}

func (h *CartHandler) clearCart(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "missing or invalid token", http.StatusUnauthorized)
		return
	}

	cart, err := h.service.clearCart(r.Context(), user.ID)
	if err != nil {
		log.Printf("clear cart: %v", err)
		http.Error(w, "failed to clear cart", http.StatusInternalServerError)
		return
	}
	writeJSONWithStatus(w, http.StatusOK, cart)
}

type updateItemRequest struct {
	Quantity int `json:"quantity"`
}

func (h *CartHandler) updateItem(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "missing or invalid token", http.StatusUnauthorized)
		return
	}

	articleID, err := strconv.Atoi(r.PathValue("articleId"))
	if err != nil || articleID < 1 {
		http.Error(w, "invalid article id", http.StatusBadRequest)
		return
	}

	var req updateItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	cart, err := h.service.updateQuantity(r.Context(), user.ID, articleID, req.Quantity)
	switch {
	case errors.Is(err, errInvalidQuantity):
		http.Error(w, "invalid quantity", http.StatusBadRequest)
	case errors.Is(err, errStockExceeded):
		http.Error(w, "requested quantity exceeds available stock", http.StatusConflict)
	case errors.Is(err, errCartItemNotFound):
		http.Error(w, "item is not in the cart", http.StatusNotFound)
	case err != nil:
		log.Printf("update cart item request: %v", err)
		http.Error(w, "failed to update cart item", http.StatusInternalServerError)
	default:
		writeJSONWithStatus(w, http.StatusOK, cart)
	}
}

func (h *CartHandler) confirmCart(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.UserFromContext(r.Context())
	var stockErr *InsufficientStockError
	if !ok {
		http.Error(w, "missing or invalid token", http.StatusUnauthorized)
		return
	}

	cart, err := h.service.confirm(r.Context(), user.ID)
	switch {
	case errors.Is(err, errCartEmpty):
		writeJSONWithStatus(w, http.StatusConflict, confirmErrorResponse{Error: "cart_empty"})
	case errors.As(err, &stockErr):
		writeJSONWithStatus(w, http.StatusConflict, confirmErrorResponse{Error: "insufficient_stock", Items: stockErr.Items})
	case err != nil:
		log.Printf("confirm cart request: %v", err)
		http.Error(w, "failed to confirm cart", http.StatusInternalServerError)
	default:
		writeJSONWithStatus(w, http.StatusOK, cart)
	}
}

func writeJSONWithStatus(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode response: %v", err)
	}
}
