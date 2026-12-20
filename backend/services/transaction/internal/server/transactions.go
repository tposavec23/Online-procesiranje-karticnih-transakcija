package server

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"
	"uuid"

	"sevenpay/backend/libs/auth"
	"sevenpay/backend/services/transaction/internal/transaction"
)

const maxBodyBytes = 8 * 1024

type transactionResponse struct {
	ID            uuid.UUID `json:"id"`
	MerchantID    int       `json:"merchantId"`
	Amount        int64     `json:"amount"`
	Status        string    `json:"status"`
	DeclineReason string    `json:"declineReason,omitempty"`
	Bank          string    `json:"bank"`
	CardLast4     string    `json:"cardLast4"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

func toResponse(tx transaction.Transaction) transactionResponse {
	return transactionResponse{
		ID:            tx.ID,
		MerchantID:    tx.MerchantID,
		Amount:        int64(tx.Amount),
		Status:        string(tx.Status),
		DeclineReason: string(tx.DeclineReason),
		Bank:          string(tx.Bank),
		CardLast4:     tx.CardLast4,
		CreatedAt:     tx.CreatedAt,
		UpdatedAt:     tx.UpdatedAt,
	}
}

func handleCharge(logger *slog.Logger, transactions *transaction.Service) http.Handler {
	type item struct {
		Code      string `json:"code"`
		UnitPrice int64  `json:"unitPrice"`
		Quantity  int64  `json:"quantity"`
	}
	type request struct {
		PAN    string `json:"pan"`
		Expiry string `json:"expiry"`
		Items  []item `json:"items"`
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("Idempotency-Key")
		if key == "" {
			writeFieldError(w, logger, "Idempotency-Key", "required")
			return
		}
		idempotencyKey, err := uuid.Parse(key)
		if err != nil {
			writeFieldError(w, logger, "Idempotency-Key", "invalid")
			return
		}

		var body request
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(&body); err != nil {
			writeError(w, logger, http.StatusBadRequest, "invalid request body")
			return
		}
		// From here on the card number exists only inside Card, which cannot be logged.
		card, err := transaction.NewCard(body.PAN, body.Expiry)
		if verr, ok := errors.AsType[*transaction.ValidationError](err); ok {
			writeFieldError(w, logger, verr.Field, verr.Code)
			return
		}
		user, _ := auth.UserFromContext(r.Context()) // RequireRole has put the merchant in the context
		req := transaction.ChargeRequest{
			MerchantID:     user.ID,
			IdempotencyKey: idempotencyKey,
			Card:           card,
			Items:          make([]transaction.Item, 0, len(body.Items)),
		}
		for _, it := range body.Items {
			req.Items = append(req.Items, transaction.Item{
				Code:      it.Code,
				UnitPrice: transaction.Amount(it.UnitPrice),
				Quantity:  it.Quantity,
			})
		}

		tx, created, err := transactions.Charge(r.Context(), req)
		if verr, ok := errors.AsType[*transaction.ValidationError](err); ok {
			writeFieldError(w, logger, verr.Field, verr.Code)
			return
		}
		log := logger.With("merchant_id", user.ID, "idempotency_key", idempotencyKey)
		switch {
		case errors.Is(err, transaction.ErrBankInvalidRequest):
			log.Warn("bank did not accept the charge request", "error", err)
			writeError(w, logger, http.StatusBadRequest, "request not accepted by the bank")
		case err != nil:
			log.Error("charge failed", "error", err)
			writeError(w, logger, http.StatusInternalServerError, "charge failed")
		case created:
			w.Header().Set("Location", "/api/transactions/"+tx.ID.String())
			writeJSON(w, logger, http.StatusCreated, toResponse(tx))
		default:
			writeJSON(w, logger, http.StatusOK, toResponse(tx))
		}
	})
}

type salesTotalResponse struct {
	Total         int64 `json:"total"`
	ApprovedCount int   `json:"approvedCount"`
	DeclinedCount int   `json:"declinedCount"`
}

func handleSalesTotal(logger *slog.Logger, transactions *transaction.Service) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		from, ok := parseTimeParam(w, r, logger, "from")
		if !ok {
			return
		}
		to, ok := parseTimeParam(w, r, logger, "to")
		if !ok {
			return
		}
		user, _ := auth.UserFromContext(r.Context()) // RequireRole has put the merchant in the context

		total, err := transactions.SalesTotal(r.Context(), user.ID, from, to)
		if verr, ok := errors.AsType[*transaction.ValidationError](err); ok {
			writeFieldError(w, logger, verr.Field, verr.Code)
			return
		}
		if err != nil {
			logger.Error("sales total failed", "merchant_id", user.ID, "error", err)
			writeError(w, logger, http.StatusInternalServerError, "sales total failed")
			return
		}

		writeJSON(w, logger, http.StatusOK, salesTotalResponse{
			Total:         int64(total.Total),
			ApprovedCount: total.ApprovedCount,
			DeclinedCount: total.DeclinedCount,
		})
	})
}

// parseTimeParam reads an RFC 3339 time, such as 2026-11-03T00:00:00+01:00, from the query parameter name. When the
// parameter is missing or invalid it writes the error and reports false.
func parseTimeParam(w http.ResponseWriter, r *http.Request, logger *slog.Logger, name string) (time.Time, bool) {
	value := r.URL.Query().Get(name)
	if value == "" {
		writeFieldError(w, logger, name, "required")
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339, value)
	if err != nil {
		writeFieldError(w, logger, name, "invalid")
		return time.Time{}, false
	}

	return t, true
}
