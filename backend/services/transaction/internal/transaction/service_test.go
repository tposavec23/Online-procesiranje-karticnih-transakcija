package transaction_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"sevenpay/backend/services/transaction/internal/transaction"
)

var discardLogger = slog.New(slog.DiscardHandler)

// fakeRepository keeps transactions in memory by idempotency key.
type fakeRepository struct {
	byKey     map[uuid.UUID]transaction.Transaction
	items     map[uuid.UUID][]transaction.Item
	createErr error
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{
		byKey: map[uuid.UUID]transaction.Transaction{},
		items: map[uuid.UUID][]transaction.Item{},
	}
}

func (r *fakeRepository) CreateOrGet(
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

func (r *fakeRepository) Approve(
	ctx context.Context,
	id uuid.UUID,
) (transaction.Transaction, error) {
	return r.saveResult(ctx, id, transaction.StatusApproved, "")
}

func (r *fakeRepository) Decline(
	ctx context.Context,
	id uuid.UUID,
	reason transaction.DeclineReason,
) (transaction.Transaction, error) {
	return r.saveResult(ctx, id, transaction.StatusDeclined, reason)
}

func (r *fakeRepository) saveResult(
	ctx context.Context,
	id uuid.UUID,
	status transaction.Status,
	reason transaction.DeclineReason,
) (transaction.Transaction, error) {
	if err := ctx.Err(); err != nil {
		return transaction.Transaction{}, err
	}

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

// authorizerFunc lets a test stand in for the bank.
type authorizerFunc func(ctx context.Context, a transaction.Authorization) error

func (f authorizerFunc) Authorize(
	ctx context.Context,
	a transaction.Authorization,
) error {
	return f(ctx, a)
}

func exampleRequest(t *testing.T) transaction.ChargeRequest {
	t.Helper()

	card, err := transaction.NewCard(examplePAN, "2705")
	require.NoError(t, err)

	return transaction.ChargeRequest{
		MerchantID:     7,
		IdempotencyKey: uuid.New(),
		Card:           card,
		Items: []transaction.Item{
			{Code: "123456-7890", UnitPrice: 400, Quantity: 3},
			{Code: "AFF-32-423", UnitPrice: 99, Quantity: 1},
		},
	}
}

func TestCharge_approved(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	req := exampleRequest(t)

	var got transaction.Authorization
	var deadline time.Time

	authorizer := authorizerFunc(func(
		ctx context.Context,
		a transaction.Authorization,
	) error {
		got = a
		deadline, _ = ctx.Deadline()

		assert.Equal(t, req.Items, repo.items[req.IdempotencyKey])
		assert.Equal(
			t,
			transaction.StatusPending,
			repo.byKey[req.IdempotencyKey].Status,
		)

		return nil
	})

	tx, created, err := transaction.NewService(
		repo, authorizer, discardLogger,
	).Charge(t.Context(), req)

	require.NoError(t, err)
	assert.True(t, created)
	assert.Equal(t, transaction.StatusApproved, tx.Status)
	assert.Equal(t, transaction.Amount(1299), tx.Amount)
	assert.Equal(t, transaction.Bank1, tx.Bank)
	assert.Equal(t, "6173", tx.CardLast4)
	assert.Equal(t, 7, tx.MerchantID)
	assert.Equal(t, examplePAN, got.Card.PAN())
	assert.Equal(t, transaction.Amount(1299), got.Amount)
	assert.Equal(t, req.Items, got.Items)
	assert.Equal(t, req.Items, repo.items[req.IdempotencyKey])

	assert.WithinDuration(
		t,
		time.Now().Add(8*time.Second),
		deadline,
		time.Second,
		"the bank call must have a deadline",
	)
}

func TestCharge_declined(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()

	authorizer := authorizerFunc(func(
		context.Context,
		transaction.Authorization,
	) error {
		return transaction.ErrBankDeclined
	})

	tx, created, err := transaction.NewService(
		repo, authorizer, discardLogger,
	).Charge(t.Context(), exampleRequest(t))

	require.NoError(t, err, "a declined charge is a result, not an error")
	assert.True(t, created)
	assert.Equal(t, transaction.StatusDeclined, tx.Status)
	assert.Equal(t, transaction.DeclineReasonIssuerDeclined, tx.DeclineReason)
}

func TestCharge_sameKey(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	calls := 0

	authorizer := authorizerFunc(func(
		context.Context,
		transaction.Authorization,
	) error {
		calls++
		return nil
	})

	service := transaction.NewService(repo, authorizer, discardLogger)
	req := exampleRequest(t)

	first, _, err := service.Charge(t.Context(), req)
	require.NoError(t, err)

	again, created, err := service.Charge(t.Context(), req)

	require.NoError(t, err)
	assert.False(t, created)
	assert.Equal(t, first, again)
	assert.Equal(t, 1, calls, "the bank must not be asked again for the same key")
	assert.Len(t, repo.byKey, 1)
	assert.Len(t, repo.items, 1)
	assert.Equal(t, req.Items, repo.items[req.IdempotencyKey])
}

func TestCharge_bankUnavailable(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	req := exampleRequest(t)
	calls := 0

	authorizer := authorizerFunc(func(
		context.Context,
		transaction.Authorization,
	) error {
		calls++
		return errors.New("connection refused")
	})

	service := transaction.NewService(repo, authorizer, discardLogger)

	tx, created, err := service.Charge(t.Context(), req)

	require.NoError(t, err)
	assert.True(t, created)
	assert.Equal(t, transaction.StatusPending, tx.Status)
	assert.Empty(t, tx.DeclineReason)
	assert.Equal(t, req.Items, repo.items[req.IdempotencyKey])

	again, created, err := service.Charge(t.Context(), req)

	require.NoError(t, err)
	assert.False(t, created)
	assert.Equal(t, tx, again)
	assert.Equal(t, 1, calls)
}

func TestCharge_bankInvalidRequest(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	req := exampleRequest(t)
	calls := 0

	authorizer := authorizerFunc(func(
		context.Context,
		transaction.Authorization,
	) error {
		calls++
		return transaction.ErrBankInvalidRequest
	})

	service := transaction.NewService(repo, authorizer, discardLogger)

	_, _, err := service.Charge(t.Context(), req)

	require.ErrorIs(t, err, transaction.ErrBankInvalidRequest)

	stored := repo.byKey[req.IdempotencyKey]

	assert.Equal(t, transaction.StatusDeclined, stored.Status)
	assert.Equal(
		t,
		transaction.DeclineReasonInvalidRequest,
		stored.DeclineReason,
	)

	_, created, err := service.Charge(t.Context(), req)

	require.ErrorIs(t, err, transaction.ErrBankInvalidRequest)
	assert.False(t, created)
	assert.Equal(t, 1, calls)
}

func TestCharge_insufficientStock(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	repo.createErr = transaction.ErrInsufficientStock

	calls := 0

	authorizer := authorizerFunc(func(
		context.Context,
		transaction.Authorization,
	) error {
		calls++
		return nil
	})

	tx, created, err := transaction.NewService(
		repo, authorizer, discardLogger,
	).Charge(t.Context(), exampleRequest(t))

	require.ErrorIs(t, err, transaction.ErrInsufficientStock)
	assert.False(t, created)
	assert.Empty(t, tx)
	assert.Empty(t, repo.byKey)
	assert.Empty(t, repo.items)
	assert.Zero(t, calls, "the bank must not be called when stock is insufficient")
}

func TestCharge_invalidPrice(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()

	repo.createErr = &transaction.ValidationError{
		Field: "items.unitPrice",
		Code:  "invalid",
	}

	calls := 0

	authorizer := authorizerFunc(func(
		context.Context,
		transaction.Authorization,
	) error {
		calls++
		return nil
	})

	_, created, err := transaction.NewService(
		repo, authorizer, discardLogger,
	).Charge(t.Context(), exampleRequest(t))

	var verr *transaction.ValidationError

	require.ErrorAs(t, err, &verr)
	assert.Equal(t, "items.unitPrice", verr.Field)
	assert.Equal(t, "invalid", verr.Code)
	assert.False(t, created)
	assert.Empty(t, repo.byKey)
	assert.Empty(t, repo.items)
	assert.Zero(t, calls)
}

func TestCharge_invalidRequest(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	req := exampleRequest(t)
	req.Items = nil

	_, _, err := transaction.NewService(
		repo, authorizerFunc(nil), discardLogger,
	).Charge(t.Context(), req)

	var verr *transaction.ValidationError

	require.ErrorAs(t, err, &verr)
	assert.Empty(t, repo.byKey, "an invalid request is not stored")
	assert.Empty(t, repo.items)
}

func TestCharge_requestCancelled(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	authorizer := authorizerFunc(func(
		bankCtx context.Context,
		_ transaction.Authorization,
	) error {
		cancel()
		return bankCtx.Err()
	})

	tx, _, err := transaction.NewService(
		repo, authorizer, discardLogger,
	).Charge(ctx, exampleRequest(t))

	require.NoError(t, err, "a stored charge is finished even when the request is cancelled")
	assert.Equal(t, transaction.StatusApproved, tx.Status)
}
