package server

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"sevenpay/backend/services/bank-communication/internal/bank"
)

const (
	// bankTimeout is the deadline of one call to the bank; the server's write timeout must be longer.
	bankTimeout = 5 * time.Second
	// maxBodyBytes is far above the largest valid request (ten items fit in under 1 KiB).
	maxBodyBytes = 8 * 1024
)

func handleAuthorize(logger *slog.Logger, authorizer Authorizer) http.Handler {
	type item struct {
		Code      string `json:"code"`
		UnitPrice int64  `json:"unitPrice"`
		Quantity  int64  `json:"quantity"`
	}
	type request struct {
		PAN    string `json:"pan"`
		Expiry string `json:"expiry"`
		Amount int64  `json:"amount"`
		Items  []item `json:"items"`
	}
	type response struct {
		Result       string `json:"result"`
		ResponseCode string `json:"responseCode"`
		AuthCode     string `json:"authCode,omitempty"`
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body request
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(&body); err != nil {
			writeError(w, logger, http.StatusBadRequest, "invalid request body")
			return
		}
		req := bank.Request{PAN: body.PAN, Expiry: body.Expiry, Amount: body.Amount}
		for _, it := range body.Items {
			req.Items = append(req.Items, bank.Item{Code: it.Code, UnitPrice: it.UnitPrice, Quantity: it.Quantity})
		}

		ctx, cancel := context.WithTimeout(r.Context(), bankTimeout)
		defer cancel()
		resp, err := authorizer.Authorize(ctx, req)
		if errors.Is(err, bank.ErrInvalidRequest) {
			logger.Warn("invalid authorization request", "request", req, "error", err)
			writeError(w, logger, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, bank.ErrUnavailable) {
			logger.Error("bank unavailable", "request", req, "error", err)
			writeError(w, logger, http.StatusServiceUnavailable, "bank unavailable")
			return
		}
		if err != nil {
			logger.Error("authorize payment", "request", req, "error", err)
			writeError(w, logger, http.StatusBadGateway, "bank request failed")
			return
		}

		result := "declined"
		if resp.IsApproved {
			result = "approved"
		}
		writeJSON(w, logger, http.StatusOK, response{Result: result, ResponseCode: resp.ResponseCode, AuthCode: resp.AuthCode})
	})
}
