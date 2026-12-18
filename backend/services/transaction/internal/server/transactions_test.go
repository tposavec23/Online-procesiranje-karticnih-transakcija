package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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
	byKey     map[uuid.UUID]transaction.Transaction
	items     map[uuid.UUID][]transaction.Item
	createErr error
}

func (r *memoryRepository) CreateOrGet(
	_ context.Context,
	t transaction.PendingTransaction,
) (transaction.Transaction, bool, error) {
	if tx, ok := r.byKey[t.IdempotencyKey]; ok {
		return tx, false, nil
	}

	if r.createErr != nil {
		return transaction.Transaction{}, false, r.createErr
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
	r.items[t.IdempotencyKey] = append(
		[]transaction.Item(nil),
		t.Items...,
	)

	return tx, true, nil
}

func (r *memoryRepository) Approve(
	_ context.Context,
	id uuid.UUID,
) (transaction.Transaction, error) {
	return r.saveResult(id, transaction.StatusApproved, "")
}

func (r *memoryRepository) Decline(
	_ context.Context,
	id uuid.UUID,
	reason transaction.DeclineReason,
) (transaction.Transaction, error) {
	return r.saveResult(id, transaction.StatusDeclined, reason)
}

func (r *memoryRepository) saveResult(
	id uuid.UUID,
	status transaction.Status,
	reason transaction.DeclineReason,
) (transaction.Transaction, error) {
	for key, tx := range r.byKey {
		if tx.ID == id {
			if tx.Status != transaction.StatusPending {
				return transaction.Transaction{},
					errors.New("transaction is not pending")
			}

			tx.Status = status
			tx.DeclineReason = reason
			r.byKey[key] = tx

			return tx, nil
		}
	}

	return transaction.Transaction{}, errors.New("not found")
}

type authorizerFunc func(
	ctx context.Context,
	a transaction.Authorization,
) error

func (f authorizerFunc) Authorize(
	ctx context.Context,
	a transaction.Authorization,
) error {
	return f(ctx, a)
}

func approve(context.Context, transaction.Authorization) error {
	return nil
}

// api is the HTTP API with a simulated bank and repository.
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

	repo := &memoryRepository{
		byKey: map[uuid.UUID]transaction.Transaction{},
		items: map[uuid.UUID][]transaction.Item{},
	}

	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))

	transactions := transaction.NewService(
		repo,
		authorize,
		logger,
	)

	return api{
		handler: server.New(logger, tokens, transactions),
		tokens:  tokens,
		logs:    &logs,
		repo:    repo,
	}
}

// charge sends a charge as the user with the idempotency key.
func (a api) charge(
	t *testing.T,
	user auth.User,
	key, body string,
) *httptest.ResponseRecorder {
	t.Helper()

	token, err := a.tokens.Issue(user)
	require.NoError(t, err)

	r := httptest.NewRequest(
		http.MethodPost,
		"/api/transactions",
		strings.NewReader(body),
	)

	r.Header.Set("Authorization", "Bearer "+token)

	if key != "" {
		r.Header.Set("Idempotency-Key", key)
	}

	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, r)

	return rec
}

var merchant = auth.User{
	ID:   7,
	Role: auth.RoleMerchant,
}

func TestCharge_created(t *testing.T) {
	t.Parallel()

	a := newAPI(t, approve)

	rec := a.charge(
		t,
		merchant,
		uuid.New().String(),
		validBody,
	)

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

	assert.Equal(
		t,
		"/api/transactions/"+got.ID,
		rec.Header().Get("Location"),
	)

	assert.NotContains(t, rec.Body.String(), "3650788453316173")
	assert.NotContains(t, rec.Body.String(), "declineReason")
}

func TestCharge_declined(t *testing.T) {
	t.Parallel()

	a := newAPI(t, func(
		context.Context,
		transaction.Authorization,
	) error {
		return transaction.ErrBankDeclined
	})

	rec := a.charge(
		t,
		merchant,
		uuid.New().String(),
		validBody,
	)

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

	calls := 0

	a := newAPI(t, func(
		context.Context,
		transaction.Authorization,
	) error {
		calls++
		return errors.New("connection refused")
	})

	key := uuid.New()

	rec := a.charge(t, merchant, key.String(), validBody)

	require.Equal(t, http.StatusCreated, rec.Code)

	var got struct {
		Status        string `json:"status"`
		DeclineReason string `json:"declineReason"`
	}

	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))

	assert.Equal(t, "pending", got.Status)
	assert.Empty(t, got.DeclineReason)
	assert.NotContains(t, rec.Body.String(), "declineReason")

	assert.Equal(
		t,
		transaction.StatusPending,
		a.repo.byKey[key].Status,
	)

	assert.Len(t, a.repo.items[key], 2)

	assert.Contains(
		t,
		a.logs.String(),
		"connection refused",
		"the cause must be logged",
	)

	assert.NotContains(
		t,
		a.logs.String(),
		"3650788453316173",
		"the card number must never be logged",
	)

	again := a.charge(t, merchant, key.String(), validBody)

	assert.Equal(t, http.StatusOK, again.Code)
	assert.JSONEq(t, rec.Body.String(), again.Body.String())
	assert.Equal(t, 1, calls)
	assert.Len(t, a.repo.byKey, 1)
	assert.Len(t, a.repo.items, 1)
}

func TestCharge_sameKey(t *testing.T) {
	t.Parallel()

	calls := 0

	a := newAPI(t, func(
		context.Context,
		transaction.Authorization,
	) error {
		calls++
		return nil
	})

	key := uuid.New()

	first := a.charge(t, merchant, key.String(), validBody)

	require.Equal(t, http.StatusCreated, first.Code)

	again := a.charge(t, merchant, key.String(), validBody)

	assert.Equal(t, http.StatusOK, again.Code)
	assert.JSONEq(t, first.Body.String(), again.Body.String())

	assert.Equal(t, 1, calls)
	assert.Len(t, a.repo.byKey, 1)
	assert.Len(t, a.repo.items, 1)
	assert.Len(t, a.repo.items[key], 2)
}

func TestCharge_insufficientStock(t *testing.T) {
	t.Parallel()

	calls := 0

	a := newAPI(t, func(
		context.Context,
		transaction.Authorization,
	) error {
		calls++
		return nil
	})

	a.repo.createErr = transaction.ErrInsufficientStock

	rec := a.charge(
		t,
		merchant,
		uuid.New().String(),
		validBody,
	)

	assert.Equal(t, http.StatusConflict, rec.Code)

	assert.JSONEq(
		t,
		`{"error":"insufficient stock"}`,
		rec.Body.String(),
	)

	assert.Zero(t, calls)
	assert.Empty(t, a.repo.byKey)
	assert.Empty(t, a.repo.items)
}

func TestCharge_invalidPrice(t *testing.T) {
	t.Parallel()

	calls := 0

	a := newAPI(t, func(
		context.Context,
		transaction.Authorization,
	) error {
		calls++
		return nil
	})

	a.repo.createErr = &transaction.ValidationError{
		Field: "items.unitPrice",
		Code:  "invalid",
	}

	rec := a.charge(
		t,
		merchant,
		uuid.New().String(),
		validBody,
	)

	assert.Equal(t, http.StatusBadRequest, rec.Code)

	assert.JSONEq(
		t,
		`{"field":"items.unitPrice","error":"invalid"}`,
		rec.Body.String(),
	)

	assert.Zero(t, calls)
	assert.Empty(t, a.repo.byKey)
	assert.Empty(t, a.repo.items)
}

func TestCharge_bankInvalidRequest(t *testing.T) {
	t.Parallel()

	calls := 0

	a := newAPI(t, func(
		context.Context,
		transaction.Authorization,
	) error {
		calls++
		return transaction.ErrBankInvalidRequest
	})

	key := uuid.New()

	rec := a.charge(t, merchant, key.String(), validBody)

	require.Equal(t, http.StatusBadRequest, rec.Code)

	assert.JSONEq(
		t,
		`{"error":"request not accepted by the bank"}`,
		rec.Body.String(),
	)

	stored := a.repo.byKey[key]

	assert.Equal(t, transaction.StatusDeclined, stored.Status)

	assert.Equal(
		t,
		transaction.DeclineReasonInvalidRequest,
		stored.DeclineReason,
	)

	again := a.charge(t, merchant, key.String(), validBody)

	assert.Equal(t, http.StatusBadRequest, again.Code)
	assert.JSONEq(t, rec.Body.String(), again.Body.String())
	assert.Equal(t, 1, calls)
	assert.Len(t, a.repo.byKey, 1)
}

func TestCharge_errors(t *testing.T) {
	t.Parallel()

	bankInvalidRequest := func(
		context.Context,
		transaction.Authorization,
	) error {
		return transaction.ErrBankInvalidRequest
	}

	admin := auth.User{
		ID:   1,
		Role: auth.RoleAdmin,
	}

	tests := []struct {
		name       string
		authorize  authorizerFunc
		user       auth.User
		key        string
		body       string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "not a merchant",
			authorize:  approve,
			user:       admin,
			key:        uuid.New().String(),
			body:       validBody,
			wantStatus: http.StatusForbidden,
			wantBody:   `{"error":"forbidden"}`,
		},
		{
			name:       "no idempotency key",
			authorize:  approve,
			user:       merchant,
			key:        "",
			body:       validBody,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"field":"Idempotency-Key","error":"required"}`,
		},
		{
			name:       "invalid idempotency key",
			authorize:  approve,
			user:       merchant,
			key:        "abc",
			body:       validBody,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"field":"Idempotency-Key","error":"invalid"}`,
		},
		{
			name:       "malformed body",
			authorize:  approve,
			user:       merchant,
			key:        uuid.New().String(),
			body:       `{"pan":`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error":"invalid request body"}`,
		},
		{
			name:      "invalid card",
			authorize: approve,
			user:      merchant,
			key:       uuid.New().String(),
			body: strings.Replace(
				validBody,
				"3650788453316173",
				"3650788453316174",
				1,
			),
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"field":"pan","error":"invalid"}`,
		},
		{
			name:       "no items",
			authorize:  approve,
			user:       merchant,
			key:        uuid.New().String(),
			body:       `{"pan":"3650788453316173","expiry":"2705","items":[]}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"field":"items","error":"required"}`,
		},
		{
			name:       "rejected by the bank's format",
			authorize:  bankInvalidRequest,
			user:       merchant,
			key:        uuid.New().String(),
			body:       validBody,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error":"request not accepted by the bank"}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			a := newAPI(t, tc.authorize)

			rec := a.charge(
				t,
				tc.user,
				tc.key,
				tc.body,
			)

			assert.Equal(t, tc.wantStatus, rec.Code)
			assert.JSONEq(t, tc.wantBody, rec.Body.String())

			assert.NotContains(
				t,
				a.logs.String(),
				"3650788453316173",
				"the card number must never be logged",
			)
		})
	}
}
