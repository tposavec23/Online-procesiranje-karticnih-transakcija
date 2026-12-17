package simulator

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

const maxBodyBytes = 8 * 1024

// httpSaleResponse is Bank 2's decision on a sale.
type httpSaleResponse struct {
	Result   string `json:"result"`             // approved or declined
	Reason   string `json:"reason,omitempty"`   // only for a declined sale
	AuthCode string `json:"authCode,omitempty"` // only for an approved sale
}

// NewHTTPHandler returns the HTTP API of Bank 2. It answers every sale with a decision (see declineReason), or with
// 400 when the request is not a valid sale.
func NewHTTPHandler(logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("POST /api/sales", handleHTTPSale(logger))

	return mux
}

func handleHTTPSale(logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var sale httpSale
		err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(&sale)
		if err != nil || sale.PAN == "" || sale.Expiry == "" || sale.Amount < 1 {
			logger.Warn("invalid http sale request")
			writeJSON(w, logger, http.StatusBadRequest, map[string]string{"error": "invalid sale request"})
			return
		}

		if reason := declineReason(sale, time.Now()); reason != "" {
			logger.Info("http sale declined", "amount", sale.Amount, "reason", reason)
			writeJSON(w, logger, http.StatusOK, httpSaleResponse{Result: "declined", Reason: reason})
			return
		}

		logger.Info("http sale approved", "amount", sale.Amount)
		writeJSON(w, logger, http.StatusOK, httpSaleResponse{Result: "approved", AuthCode: newAuthCode()})
	})
}

func writeJSON(w http.ResponseWriter, logger *slog.Logger, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		logger.Warn("write response", "error", err)
	}
}
