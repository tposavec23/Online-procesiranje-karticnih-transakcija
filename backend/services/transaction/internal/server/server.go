// Package server is the HTTP API of the transaction service.
package server

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"sevenpay/backend/libs/auth"
	"sevenpay/backend/services/transaction/internal/transaction"
)

// New returns the HTTP API of the service. Only merchants can charge a card and see the store's transactions and
// sales total.
func New(logger *slog.Logger, tokens *auth.Tokens, transactions *transaction.Service) http.Handler {
	mux := http.NewServeMux()
	merchant := tokens.RequireRole(auth.RoleMerchant)
	mux.Handle("POST /api/transactions", merchant(handleCharge(logger, transactions)))
	mux.Handle("GET /api/transactions", merchant(handleList(logger, transactions)))
	mux.Handle("GET /api/transactions/{id}", merchant(handleGet(logger, transactions)))
	mux.Handle("GET /api/sales/total", merchant(handleSalesTotal(logger, transactions)))

	return mux
}

func writeJSON(w http.ResponseWriter, logger *slog.Logger, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		logger.Warn("write response", "error", err)
	}
}

func writeError(w http.ResponseWriter, logger *slog.Logger, status int, message string) {
	writeJSON(w, logger, status, map[string]string{"error": message})
}

func writeFieldError(w http.ResponseWriter, logger *slog.Logger, field, code string) {
	writeJSON(w, logger, http.StatusBadRequest, map[string]string{"field": field, "error": code})
}
