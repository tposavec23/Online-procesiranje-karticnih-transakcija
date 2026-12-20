package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"sevenpay/backend/libs/auth"
	"sevenpay/backend/services/transaction/internal/server"
	"sevenpay/backend/services/transaction/internal/transaction"
)

const (
	secret    = "test-secret-of-at-least-32-bytes!"
	validBody = `{"pan":"3650788453316173","expiry":"2705",
		"items":[{"code":"123456-7890","unitPrice":400,"quantity":3},{"code":"AFF-32-423","unitPrice":99,"quantity":1}]}`
)

// memoryRepository keeps transactions in memory by idempotency key.
type memoryRepository struct {
	byKey map[uuid.UUID]transaction.Transaction
}

func (r *memoryRepository) CreateOrGet(
	_ context.Context,
	t transaction.PendingTransaction,
) (transaction.Transaction, bool, error) {
	if tx, ok := r.byKey[t.IdempotencyKey]; ok {
		return tx, false, nil
	}
	tx := transaction.Transaction{
		ID:         uuid.NewV7(),
		MerchantID: t.MerchantID,
		Amount:     t.Amount,
		Status:     transaction.StatusPending,
		Bank:       t.Bank,
		CardLast4:  t.CardLast4,
	}
	r.byKey[t.IdempotencyKey] = tx

	return tx, true, nil
}

func (r *memoryRepository) Approve(_ context.Context, id uuid.UUID) (transaction.Transaction, error) {
	return r.saveResult(id, transaction.StatusApproved, "")
}

func (r *memoryRepository) Decline(
	_ context.Context,
	id uuid.UUID,
	reason transaction.DeclineReason,
) (transaction.Transaction, error) {
	return r.saveResult(id, transaction.StatusDeclined, reason)
}

// SalesTotal sums up the merchant's stored transactions. It ignores the period, because the transactions kept here
// have no creation time; the period itself is tested in the postgres package.
func (r *memoryRepository) SalesTotal(
	_ context.Context,
	merchantID int,
	_, _ time.Time,
) (transaction.SalesTotal, error) {
	var total transaction.SalesTotal
	for _, tx := range r.byKey {
		if tx.MerchantID != merchantID {
			continue
		}
		switch tx.Status {
		case transaction.StatusApproved:
			total.Total += tx.Amount
			total.ApprovedCount++
		case transaction.StatusDeclined:
			total.DeclinedCount++
		}
	}

	return total, nil
}

func (r *memoryRepository) saveResult(
	id uuid.UUID,
	status transaction.Status,
	reason transaction.DeclineReason,
) (transaction.Transaction, error) {
	for key, tx := range r.byKey {
		if tx.ID == id {
			tx.Status = status
			tx.DeclineReason = reason
			r.byKey[key] = tx
			return tx, nil
		}
	}

	return transaction.Transaction{}, errors.New("not found")
}

type authorizerFunc func(ctx context.Context, a transaction.Authorization) error

func (f authorizerFunc) Authorize(ctx context.Context, a transaction.Authorization) error {
	return f(ctx, a)
}

func approve(context.Context, transaction.Authorization) error { return nil }

// api is the HTTP API with a bank that answers with authorize, and the buffer it logs to.
type api struct {
	handler http.Handler
	tokens  *auth.Tokens
	logs    *bytes.Buffer
}

func newAPI(t *testing.T, authorize authorizerFunc) api {
	t.Helper()

	tokens, err := auth.New(secret)
	require.NoError(t, err)
	repo := &memoryRepository{byKey: map[uuid.UUID]transaction.Transaction{}}
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))

	banks := []transaction.BankRoute{{Bank: "bank1", Prefixes: []string{"3"}, Authorizer: authorize}}
	transactions := transaction.NewService(repo, banks, logger)

	return api{handler: server.New(logger, tokens, transactions), tokens: tokens, logs: &logs}
}

// charge sends a charge as the user with the idempotency key; an empty key leaves the header out.
func (a api) charge(t *testing.T, user auth.User, key, body string) *httptest.ResponseRecorder {
	t.Helper()

	token, err := a.tokens.Issue(user)
	require.NoError(t, err)
	r := httptest.NewRequest(http.MethodPost, "/api/transactions", strings.NewReader(body))
	r.Header.Set("Authorization", "Bearer "+token)
	if key != "" {
		r.Header.Set("Idempotency-Key", key)
	}
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, r)

	return rec
}

var merchant = auth.User{ID: 7, Role: auth.RoleMerchant}

func TestCharge_created(t *testing.T) {
	t.Parallel()

	a := newAPI(t, approve)

	rec := a.charge(t, merchant, uuid.New().String(), validBody)

	require.Equal(t, http.StatusCreated, rec.Code)
	var got struct {
		ID         string `json:"id"`
		MerchantID int    `json:"merchantId"`
		Amount     int64  `json:"amount"`
		Status     string `json:"status"`
		Bank       string `json:"bank"`
		CardLast4  string `json:"cardLast4"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	assert.Equal(t, "approved", got.Status)
	assert.Equal(t, int64(1299), got.Amount)
	assert.Equal(t, 7, got.MerchantID)
	assert.Equal(t, "bank1", got.Bank)
	assert.Equal(t, "6173", got.CardLast4)
	assert.Equal(t, "/api/transactions/"+got.ID, rec.Header().Get("Location"))
	assert.NotContains(t, rec.Body.String(), "3650788453316173")
	assert.NotContains(t, rec.Body.String(), "declineReason", "only a declined transaction has a decline reason")
}

func TestCharge_declined(t *testing.T) {
	t.Parallel()

	a := newAPI(t, func(context.Context, transaction.Authorization) error { return transaction.ErrBankDeclined })

	rec := a.charge(t, merchant, uuid.New().String(), validBody)

	require.Equal(t, http.StatusCreated, rec.Code)
	var got struct {
		Status        string `json:"status"`
		DeclineReason string `json:"declineReason"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	assert.Equal(t, "declined", got.Status)
	assert.Equal(t, "issuer_declined", got.DeclineReason)
}

func TestCharge_bankUnavailable(t *testing.T) {
	t.Parallel()

	a := newAPI(t, func(context.Context, transaction.Authorization) error { return errors.New("connection refused") })

	rec := a.charge(t, merchant, uuid.New().String(), validBody)

	require.Equal(t, http.StatusCreated, rec.Code)
	var got struct {
		Status        string `json:"status"`
		DeclineReason string `json:"declineReason"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	assert.Equal(t, "declined", got.Status)
	assert.Equal(t, "bank_unavailable", got.DeclineReason)
	assert.Contains(t, a.logs.String(), "connection refused", "the cause must be logged")
	assert.NotContains(t, a.logs.String(), "3650788453316173", "the card number must never be logged")
}

func TestCharge_sameKey(t *testing.T) {
	t.Parallel()

	a := newAPI(t, approve)
	key := uuid.New().String()
	first := a.charge(t, merchant, key, validBody)
	require.Equal(t, http.StatusCreated, first.Code)

	again := a.charge(t, merchant, key, validBody)

	assert.Equal(t, http.StatusOK, again.Code)
	assert.JSONEq(t, first.Body.String(), again.Body.String())
}

func TestCharge_errors(t *testing.T) {
	t.Parallel()

	bankInvalidRequest := func(context.Context, transaction.Authorization) error {
		return transaction.ErrBankInvalidRequest
	}
	admin := auth.User{ID: 1, Role: auth.RoleAdmin}

	tests := []struct {
		name       string
		authorize  authorizerFunc
		user       auth.User
		key        string
		body       string
		wantStatus int
		wantBody   string
	}{
		{name: "not a merchant", authorize: approve, user: admin, key: uuid.New().String(), body: validBody,
			wantStatus: http.StatusForbidden, wantBody: `{"error":"forbidden"}`},
		{name: "no idempotency key", authorize: approve, user: merchant, key: "", body: validBody,
			wantStatus: http.StatusBadRequest, wantBody: `{"field":"Idempotency-Key","error":"required"}`},
		{name: "invalid idempotency key", authorize: approve, user: merchant, key: "abc", body: validBody,
			wantStatus: http.StatusBadRequest, wantBody: `{"field":"Idempotency-Key","error":"invalid"}`},
		{name: "malformed body", authorize: approve, user: merchant, key: uuid.New().String(), body: `{"pan":`,
			wantStatus: http.StatusBadRequest, wantBody: `{"error":"invalid request body"}`},
		{name: "invalid card", authorize: approve, user: merchant, key: uuid.New().String(),
			body:       strings.Replace(validBody, "3650788453316173", "3650788453316174", 1),
			wantStatus: http.StatusBadRequest, wantBody: `{"field":"pan","error":"invalid"}`},
		{name: "no items", authorize: approve, user: merchant, key: uuid.New().String(),
			body:       `{"pan":"3650788453316173","expiry":"2705","items":[]}`,
			wantStatus: http.StatusBadRequest, wantBody: `{"field":"items","error":"required"}`},
		{name: "rejected by the bank's format", authorize: bankInvalidRequest, user: merchant, key: uuid.New().String(),
			body: validBody, wantStatus: http.StatusBadRequest, wantBody: `{"error":"request not accepted by the bank"}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			a := newAPI(t, tc.authorize)

			rec := a.charge(t, tc.user, tc.key, tc.body)

			assert.Equal(t, tc.wantStatus, rec.Code)
			assert.JSONEq(t, tc.wantBody, rec.Body.String())
			assert.NotContains(t, a.logs.String(), "3650788453316173", "the card number must never be logged")
		})
	}
}

// salesTotal asks for the sales total as the user with the query parameters from and to; an empty value leaves the
// parameter out.
func (a api) salesTotal(t *testing.T, user auth.User, from, to string) *httptest.ResponseRecorder {
	t.Helper()

	query := url.Values{}
	if from != "" {
		query.Set("from", from)
	}
	if to != "" {
		query.Set("to", to)
	}
	token, err := a.tokens.Issue(user)
	require.NoError(t, err)
	r := httptest.NewRequest(http.MethodGet, "/api/transactions/total?"+query.Encode(), nil)
	r.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, r)

	return rec
}

const (
	periodFrom = "2026-11-03T00:00:00+01:00"
	periodTo   = "2026-11-06T00:00:00+01:00"
)

func TestSalesTotal(t *testing.T) {
	t.Parallel()

	// The bank declines every charge over 20.00 EUR.
	a := newAPI(t, func(_ context.Context, authorization transaction.Authorization) error {
		if authorization.Amount > 2000 {
			return transaction.ErrBankDeclined
		}
		return nil
	})
	declinedBody := `{"pan":"3650788453316173","expiry":"2705","items":[{"code":"AFF-32-423","unitPrice":3000,"quantity":1}]}`
	otherMerchant := auth.User{ID: 8, Role: auth.RoleMerchant}
	require.Equal(t, http.StatusCreated, a.charge(t, merchant, uuid.New().String(), validBody).Code)
	require.Equal(t, http.StatusCreated, a.charge(t, merchant, uuid.New().String(), validBody).Code)
	require.Equal(t, http.StatusCreated, a.charge(t, merchant, uuid.New().String(), declinedBody).Code)
	require.Equal(t, http.StatusCreated, a.charge(t, otherMerchant, uuid.New().String(), validBody).Code)

	rec := a.salesTotal(t, merchant, periodFrom, periodTo)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"total":2598,"approvedCount":2,"declinedCount":1}`, rec.Body.String(),
		"two approved charges of 12.99 EUR; the declined one and the other merchant's are not in the total")
}

func TestSalesTotal_noSales(t *testing.T) {
	t.Parallel()

	a := newAPI(t, approve)

	rec := a.salesTotal(t, merchant, periodFrom, periodTo)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"total":0,"approvedCount":0,"declinedCount":0}`, rec.Body.String())
}

func TestSalesTotal_errors(t *testing.T) {
	t.Parallel()

	admin := auth.User{ID: 1, Role: auth.RoleAdmin}
	tests := []struct {
		name       string
		user       auth.User
		from, to   string
		wantStatus int
		wantBody   string
	}{
		{name: "not a merchant", user: admin, from: periodFrom, to: periodTo,
			wantStatus: http.StatusForbidden, wantBody: `{"error":"forbidden"}`},
		{name: "no from", user: merchant, from: "", to: periodTo,
			wantStatus: http.StatusBadRequest, wantBody: `{"field":"from","error":"required"}`},
		{name: "invalid from", user: merchant, from: "03.11.2026.", to: periodTo,
			wantStatus: http.StatusBadRequest, wantBody: `{"field":"from","error":"invalid"}`},
		{name: "no to", user: merchant, from: periodFrom, to: "",
			wantStatus: http.StatusBadRequest, wantBody: `{"field":"to","error":"required"}`},
		{name: "from after to", user: merchant, from: periodTo, to: periodFrom,
			wantStatus: http.StatusBadRequest, wantBody: `{"field":"to","error":"invalid"}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			a := newAPI(t, approve)

			rec := a.salesTotal(t, tc.user, tc.from, tc.to)

			assert.Equal(t, tc.wantStatus, rec.Code)
			assert.JSONEq(t, tc.wantBody, rec.Body.String())
		})
	}
}
