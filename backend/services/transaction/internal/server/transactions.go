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

// handleList answers with the transactions of the whole store, the newest first.
func handleList(logger *slog.Logger, transactions *transaction.Service) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		list, err := transactions.List(r.Context())
		if err != nil {
			logger.Error("list transactions failed", "error", err)
			writeError(w, logger, http.StatusInternalServerError, "list transactions failed")
			return
		}

		// Not nil, so a store with no transactions gets [] and not null.
		response := make([]transactionResponse, 0, len(list))
		for _, tx := range list {
			response = append(response, toResponse(tx))
		}
		writeJSON(w, logger, http.StatusOK, response)
	})
}

// handleGet answers with one transaction of the store.
func handleGet(logger *slog.Logger, transactions *transaction.Service) http.Handler {
	// transactionDetailsResponse is a transaction with all of its stored fields.
	type transactionDetailsResponse struct {
		transactionResponse
		IdempotencyKey uuid.UUID `json:"idempotencyKey"`
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			writeFieldError(w, logger, "id", "invalid")
			return
		}

		tx, err := transactions.Get(r.Context(), id)
		switch {
		case errors.Is(err, transaction.ErrNotFound):
			writeError(w, logger, http.StatusNotFound, "transaction not found")
		case err != nil:
			logger.Error("get transaction failed", "transaction_id", id, "error", err)
			writeError(w, logger, http.StatusInternalServerError, "get transaction failed")
		default:
			writeJSON(w, logger, http.StatusOK, transactionDetailsResponse{
				transactionResponse: toResponse(tx),
				IdempotencyKey:      tx.IdempotencyKey,
			})
		}
	})
}
