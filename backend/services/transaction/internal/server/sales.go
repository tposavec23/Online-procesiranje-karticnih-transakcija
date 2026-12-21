package server

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"sevenpay/backend/services/transaction/internal/transaction"
)

// handleSalesTotal answers with the sales total of the whole store in the period given by the query parameters
// from and to.
func handleSalesTotal(logger *slog.Logger, transactions *transaction.Service) http.Handler {
	type response struct {
		Total         int64 `json:"total"`
		ApprovedCount int   `json:"approvedCount"`
		DeclinedCount int   `json:"declinedCount"`
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		from, ok := parseTimeParam(w, r, logger, "from")
		if !ok {
			return
		}
		to, ok := parseTimeParam(w, r, logger, "to")
		if !ok {
			return
		}

		total, err := transactions.SalesTotal(r.Context(), from, to)
		if verr, ok := errors.AsType[*transaction.ValidationError](err); ok {
			writeFieldError(w, logger, verr.Field, verr.Code)
			return
		}
		if err != nil {
			logger.Error("sales total failed", "error", err)
			writeError(w, logger, http.StatusInternalServerError, "sales total failed")
			return
		}

		writeJSON(w, logger, http.StatusOK, response{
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
