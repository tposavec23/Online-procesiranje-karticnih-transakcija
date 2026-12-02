// Package server is the HTTP API of the bank-communication service.
package server

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"sevenpay/backend/services/bank-communication/internal/bank"
)

// Authorizer asks a bank to authorize a payment. It returns an error wrapping bank.ErrInvalidRequest
// for a request the bank's format does not accept, and an error for any other failure, including a
// payment that is not approved. h2hclient.Client implements it for Bank 1; Bank 2 will later add its
// own implementation.
type Authorizer interface {
	Authorize(ctx context.Context, req bank.Request) (bank.Response, error)
}

// New returns the HTTP API of the service.
func New(logger *slog.Logger, authorizer Authorizer) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("POST /api/authorizations", handleAuthorize(logger, authorizer))

	return mux
}

func writeJSON(w http.ResponseWriter, logger *slog.Logger, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		logger.Warn("write response", "error", err)
	}
}

func writeError(w http.ResponseWriter, logger *slog.Logger, status int, message string) {
	writeJSON(w, logger, status, map[string]string{"error": message})
}
