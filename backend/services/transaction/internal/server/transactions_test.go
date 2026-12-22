package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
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
	byKey   map[uuid.UUID]transaction.Transaction
	listErr error
}

func (r *memoryRepository) CreateOrGet(
	_ context.Context,
	t transaction.PendingTransaction,
) (transaction.Transaction, bool, error) {
	if tx, ok := r.byKey[t.IdempotencyKey]; ok {
		return tx, false, nil
	}
	tx := transaction.Transaction{
		ID:             uuid.NewV7(),
		MerchantID:     t.MerchantID,
		Amount:         t.Amount,
		Status:         transaction.StatusPending,
		Bank:           t.Bank,
		CardLast4:      t.CardLast4,
		IdempotencyKey: t.IdempotencyKey,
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

// SalesTotal sums up all stored transactions. It ignores the period, because the transactions kept here have no
// creation time; the period itself is tested in the postgres package.
func (r *memoryRepository) SalesTotal(_ context.Context, _, _ time.Time) (transaction.SalesTotal, error) {
	var total transaction.SalesTotal
	for _, tx := range r.byKey {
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

// List returns the newest first by id: the transactions kept here have no creation time, and a UUIDv7 grows with time.
func (r *memoryRepository) List(context.Context) ([]transaction.Transaction, error) {
	if r.listErr != nil {
		return nil, r.listErr
	}

	return slices.SortedFunc(maps.Values(r.byKey), func(a, b transaction.Transaction) int {
		return b.ID.Compare(a.ID)
	}), nil
}

// get asks for the transaction with the id as the user.
func (a api) get(t *testing.T, user auth.User, id string) *httptest.ResponseRecorder {
	t.Helper()

	token, err := a.tokens.Issue(user)
	require.NoError(t, err)
	r := httptest.NewRequest(http.MethodGet, "/api/transactions/"+id, nil)
	r.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, r)

	return rec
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

type noopStockUpdater struct{}

func (noopStockUpdater) DecreaseStock(context.Context, uuid.UUID, []transaction.Item) error {
	return nil
}

// api is the HTTP API with a bank that answers with authorize, and the buffer it logs to.
type api struct {
	handler http.Handler
	tokens  *auth.Tokens
	logs    *bytes.Buffer
	repo    *memoryRepository
}

func newAPI(t *testing.T, authorize authorizerFunc) api {
	t.Helper()

	tokens, err := auth.New(secret)
	require.NoError(t, err)
	repo := &memoryRepository{byKey: map[uuid.UUID]transaction.Transaction{}}
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))

	banks := []transaction.BankRoute{{Bank: "bank1", Prefixes: []string{"3"}, Authorizer: authorize}}
	transactions := transaction.NewService(repo, banks, logger, noopStockUpdater{})

	return api{handler: server.New(logger, tokens, transactions), tokens: tokens, logs: &logs, repo: repo}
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

// list asks for the transactions as the user.
func (a api) list(t *testing.T, user auth.User) *httptest.ResponseRecorder {
	t.Helper()

	token, err := a.tokens.Issue(user)
	require.NoError(t, err)
	r := httptest.NewRequest(http.MethodGet, "/api/transactions", nil)
	r.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, r)

	return rec
}

func TestList(t *testing.T) {
	t.Parallel()

	a := newAPI(t, approve)
	otherMerchant := auth.User{ID: 8, Role: auth.RoleMerchant}
	require.Equal(t, http.StatusCreated, a.charge(t, merchant, uuid.New().String(), validBody).Code)
	require.Equal(t, http.StatusCreated, a.charge(t, otherMerchant, uuid.New().String(), validBody).Code)

	rec := a.list(t, merchant)

	require.Equal(t, http.StatusOK, rec.Code)
	var list []struct {
		MerchantID int    `json:"merchantId"`
		Amount     int64  `json:"amount"`
		Status     string `json:"status"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &list))
	require.Len(t, list, 2, "the other merchant's transaction is included")
	assert.Equal(t, 8, list[0].MerchantID, "the newest first")
	assert.Equal(t, merchant.ID, list[1].MerchantID)
	assert.Equal(t, int64(1299), list[0].Amount)
	assert.Equal(t, "approved", list[0].Status)
}

func TestList_empty(t *testing.T) {
	t.Parallel()

	rec := newAPI(t, approve).list(t, merchant)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `[]`, rec.Body.String())
}

func TestList_notMerchant(t *testing.T) {
	t.Parallel()

	rec := newAPI(t, approve).list(t, auth.User{ID: 1, Role: auth.RoleAdmin})

	assert.Equal(t, http.StatusForbidden, rec.Code)
}

func TestList_repositoryError(t *testing.T) {
	t.Parallel()

	a := newAPI(t, approve)
	a.repo.listErr = errors.New("database is down")

	rec := a.list(t, merchant)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.JSONEq(t, `{"error":"list transactions failed"}`, rec.Body.String())
}

func (r *memoryRepository) Get(_ context.Context, id uuid.UUID) (transaction.Transaction, error) {
	for _, tx := range r.byKey {
		if tx.ID == id {
			return tx, nil
		}
	}

	return transaction.Transaction{}, transaction.ErrNotFound
}

func TestGet(t *testing.T) {
	t.Parallel()

	a := newAPI(t, approve)
	key := uuid.New().String()
	charged := a.charge(t, merchant, key, validBody)
	require.Equal(t, http.StatusCreated, charged.Code)

	rec := a.get(t, merchant, strings.TrimPrefix(charged.Header().Get("Location"), "/api/transactions/"))

	require.Equal(t, http.StatusOK, rec.Code)
	var got struct {
		IdempotencyKey string `json:"idempotencyKey"`
		Amount         int64  `json:"amount"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	assert.Equal(t, key, got.IdempotencyKey)
	assert.Equal(t, int64(1299), got.Amount)
}

func TestGet_errors(t *testing.T) {
	t.Parallel()

	a := newAPI(t, approve)

	assert.Equal(t, http.StatusNotFound, a.get(t, merchant, uuid.New().String()).Code)
	assert.Equal(t, http.StatusBadRequest, a.get(t, merchant, "abc").Code)
	admin := auth.User{ID: 1, Role: auth.RoleAdmin}
	assert.Equal(t, http.StatusForbidden, a.get(t, admin, uuid.New().String()).Code)
}
