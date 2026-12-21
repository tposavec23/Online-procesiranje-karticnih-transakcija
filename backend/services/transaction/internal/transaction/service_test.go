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

// fakeRepository keeps transactions in memory by idempotency key. SalesTotal returns salesTotal and remembers the
// arguments of its last call in salesTotalArgs.
type fakeRepository struct {
	byKey          map[uuid.UUID]transaction.Transaction
	salesTotal     transaction.SalesTotal
	salesTotalArgs *salesTotalArgs
	list           []transaction.Transaction
	listErr        error
}

type salesTotalArgs struct {
	from, to time.Time
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{byKey: map[uuid.UUID]transaction.Transaction{}}
}

func (r *fakeRepository) CreateOrGet(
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

func (r *fakeRepository) Approve(ctx context.Context, id uuid.UUID) (transaction.Transaction, error) {
	return r.saveResult(ctx, id, transaction.StatusApproved, "")
}

func (r *fakeRepository) Decline(
	ctx context.Context,
	id uuid.UUID,
	reason transaction.DeclineReason,
) (transaction.Transaction, error) {
	return r.saveResult(ctx, id, transaction.StatusDeclined, reason)
}

func (r *fakeRepository) SalesTotal(_ context.Context, from, to time.Time) (transaction.SalesTotal, error) {
	r.salesTotalArgs = &salesTotalArgs{from: from, to: to}

	return r.salesTotal, nil
}
func (r *fakeRepository) List(context.Context) ([]transaction.Transaction, error) {
	return r.list, r.listErr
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

func (f authorizerFunc) Authorize(ctx context.Context, a transaction.Authorization) error {
	return f(ctx, a)
}

// bank1Only returns Bank 1, which has the card of exampleRequest, as the only bank.
func bank1Only(a transaction.Authorizer) []transaction.BankRoute {
	return []transaction.BankRoute{{Bank: "bank1", Prefixes: []string{"3", "4"}, Authorizer: a}}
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
	var got transaction.Authorization
	var deadline time.Time
	authorizer := authorizerFunc(func(ctx context.Context, a transaction.Authorization) error {
		got = a
		deadline, _ = ctx.Deadline()
		return nil
	})
	req := exampleRequest(t)

	tx, created, err := transaction.NewService(repo, bank1Only(authorizer), discardLogger, noopStockUpdater).Charge(t.Context(), req)

	require.NoError(t, err)
	assert.True(t, created)
	assert.Equal(t, transaction.StatusApproved, tx.Status)
	assert.Equal(t, transaction.Amount(1299), tx.Amount)
	assert.Equal(t, transaction.Bank("bank1"), tx.Bank)
	assert.Equal(t, "6173", tx.CardLast4)
	assert.Equal(t, 7, tx.MerchantID)
	assert.Equal(t, examplePAN, got.Card.PAN())
	assert.Equal(t, transaction.Amount(1299), got.Amount)
	assert.Equal(t, req.Items, got.Items)
	assert.WithinDuration(t, time.Now().Add(8*time.Second), deadline, time.Second, "the bank call must have a deadline")
}

func TestCharge_declined(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	authorizer := authorizerFunc(func(context.Context, transaction.Authorization) error {
		return transaction.ErrBankDeclined
	})

	tx, created, err := transaction.NewService(repo, bank1Only(authorizer), discardLogger, noopStockUpdater).Charge(t.Context(), exampleRequest(t))

	require.NoError(t, err, "a declined charge is a result, not an error")
	assert.True(t, created)
	assert.Equal(t, transaction.StatusDeclined, tx.Status)
	assert.Equal(t, transaction.DeclineReasonIssuerDeclined, tx.DeclineReason)
}

func TestCharge_sameKey(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	calls := 0
	authorizer := authorizerFunc(func(context.Context, transaction.Authorization) error {
		calls++
		return nil
	})
	service := transaction.NewService(repo, bank1Only(authorizer), discardLogger, noopStockUpdater)
	req := exampleRequest(t)
	first, _, err := service.Charge(t.Context(), req)
	require.NoError(t, err)

	again, created, err := service.Charge(t.Context(), req)

	require.NoError(t, err)
	assert.False(t, created)
	assert.Equal(t, first, again)
	assert.Equal(t, 1, calls, "the bank must not be asked again for the same key")
}

func TestCharge_bankUnavailable(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	authorizer := authorizerFunc(func(context.Context, transaction.Authorization) error {
		return errors.New("connection refused")
	})

	tx, created, err := transaction.NewService(repo, bank1Only(authorizer), discardLogger, noopStockUpdater).Charge(t.Context(), exampleRequest(t))

	require.NoError(t, err, "an unavailable bank is a result, not an error")
	assert.True(t, created)
	assert.Equal(t, transaction.StatusDeclined, tx.Status)
	assert.Equal(t, transaction.DeclineReasonBankUnavailable, tx.DeclineReason)
}

func TestCharge_bankInvalidRequest(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	authorizer := authorizerFunc(func(context.Context, transaction.Authorization) error {
		return transaction.ErrBankInvalidRequest
	})
	req := exampleRequest(t)

	_, _, err := transaction.NewService(repo, bank1Only(authorizer), discardLogger, noopStockUpdater).Charge(t.Context(), req)

	require.ErrorIs(t, err, transaction.ErrBankInvalidRequest)
	assert.Equal(t, transaction.StatusPending, repo.byKey[req.IdempotencyKey].Status, "the transaction stays pending")
}

func TestCharge_invalidRequest(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	req := exampleRequest(t)
	req.Items = nil

	_, _, err := transaction.NewService(repo, bank1Only(nil), discardLogger, noopStockUpdater).Charge(t.Context(), req)

	var verr *transaction.ValidationError
	require.ErrorAs(t, err, &verr)
	assert.Empty(t, repo.byKey, "an invalid request is not stored")
}

func TestCharge_requestCancelled(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	authorizer := authorizerFunc(func(bankCtx context.Context, _ transaction.Authorization) error {
		cancel() // the merchant's app goes while the bank decides
		return bankCtx.Err()
	})

	tx, _, err := transaction.NewService(repo, bank1Only(authorizer), discardLogger, noopStockUpdater).Charge(ctx, exampleRequest(t))

	require.NoError(t, err, "a stored charge is finished even when the request is cancelled")
	assert.Equal(t, transaction.StatusApproved, tx.Status)
}

func TestCharge_asksOnlyBankOfCard(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		pan  string
		bank transaction.Bank
	}{
		{name: "bank 1", pan: "4242424242424242", bank: "bank1"},
		{name: "bank 2", pan: "5555555555554444", bank: "bank2"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var asked []transaction.Bank
			answerAs := func(b transaction.Bank) transaction.Authorizer {
				return authorizerFunc(func(context.Context, transaction.Authorization) error {
					asked = append(asked, b)
					return nil
				})
			}
			banks := []transaction.BankRoute{
				{Bank: "bank1", Prefixes: []string{"3", "4"}, Authorizer: answerAs("bank1")},
				{Bank: "bank2", Prefixes: []string{"5"}, Authorizer: answerAs("bank2")},
			}
			card, err := transaction.NewCard(tc.pan, "2812")
			require.NoError(t, err)
			req := exampleRequest(t)
			req.Card = card

			tx, _, err := transaction.NewService(newFakeRepository(), banks, discardLogger, noopStockUpdater).Charge(t.Context(), req)

			require.NoError(t, err)
			assert.Equal(t, tc.bank, tx.Bank)
			assert.Equal(t, []transaction.Bank{tc.bank}, asked)
		})
	}
}

func TestCharge_unknownBank(t *testing.T) {
	t.Parallel()

	calls := 0
	authorizer := authorizerFunc(func(context.Context, transaction.Authorization) error {
		calls++
		return nil
	})
	card, err := transaction.NewCard("6011111111111117", "2812")
	require.NoError(t, err)
	req := exampleRequest(t)
	req.Card = card

	tx, created, err := transaction.NewService(newFakeRepository(), bank1Only(authorizer), discardLogger, noopStockUpdater).
		Charge(t.Context(), req)

	require.NoError(t, err, "a card of an unknown bank is a declined charge, not an error")
	assert.True(t, created)
	assert.Equal(t, transaction.StatusDeclined, tx.Status)
	assert.Equal(t, transaction.DeclineReasonUnknownBank, tx.DeclineReason)
	assert.Equal(t, 0, calls, "no bank must be asked")
}

func TestCharge_bank2Unavailable(t *testing.T) {
	t.Parallel()

	bank1Calls := 0
	bank1 := authorizerFunc(func(context.Context, transaction.Authorization) error {
		bank1Calls++
		return nil
	})
	bank2 := authorizerFunc(func(context.Context, transaction.Authorization) error {
		return errors.New("bank-communication answered 503 Service Unavailable: bank unavailable")
	})
	banks := []transaction.BankRoute{
		{Bank: "bank1", Prefixes: []string{"3", "4"}, Authorizer: bank1},
		{Bank: "bank2", Prefixes: []string{"5"}, Authorizer: bank2},
	}
	card, err := transaction.NewCard("5555555555554444", "2812")
	require.NoError(t, err)
	req := exampleRequest(t)
	req.Card = card

	tx, created, err := transaction.NewService(newFakeRepository(), banks, discardLogger, noopStockUpdater).Charge(t.Context(), req)

	require.NoError(t, err, "an unavailable bank is a result, not an error")
	assert.True(t, created)
	assert.Equal(t, transaction.StatusDeclined, tx.Status)
	assert.Equal(t, transaction.DeclineReasonBankUnavailable, tx.DeclineReason)
	assert.Equal(t, transaction.Bank("bank2"), tx.Bank)
	assert.Equal(t, 0, bank1Calls, "Bank 1 must not be asked instead")
}

func TestSalesTotal(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	repo.salesTotal = transaction.SalesTotal{Total: 1170, ApprovedCount: 2, DeclinedCount: 2}
	from := time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 11, 6, 0, 0, 0, 0, time.UTC)

	total, err := transaction.NewService(repo, nil, discardLogger, noopStockUpdater).SalesTotal(t.Context(), from, to)

	require.NoError(t, err)
	assert.Equal(t, repo.salesTotal, total)
	require.NotNil(t, repo.salesTotalArgs)
	assert.Equal(t, from, repo.salesTotalArgs.from)
	assert.Equal(t, to, repo.salesTotalArgs.to)
}

func TestSalesTotal_invalidPeriod(t *testing.T) {
	t.Parallel()

	day := time.Date(2026, 11, 5, 0, 0, 0, 0, time.UTC)
	tests := map[string]struct{ from, to time.Time }{
		"from after to": {from: day.AddDate(0, 0, 1), to: day},
		"empty period":  {from: day, to: day},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			repo := newFakeRepository()

			_, err := transaction.NewService(repo, nil, discardLogger, noopStockUpdater).SalesTotal(t.Context(), tt.from, tt.to)

			verr, ok := errors.AsType[*transaction.ValidationError](err)
			require.True(t, ok, "want a *ValidationError, got %v", err)
			assert.Equal(t, "to", verr.Field)
			assert.Nil(t, repo.salesTotalArgs, "the repository must not be asked")
		})
	}
}

type stockUpdaterFunc func(ctx context.Context, transactionID uuid.UUID, items []transaction.Item) error

func (f stockUpdaterFunc) DecreaseStock(ctx context.Context, transactionID uuid.UUID, items []transaction.Item) error {
	return f(ctx, transactionID, items)
}

var noopStockUpdater = stockUpdaterFunc(func(context.Context, uuid.UUID, []transaction.Item) error {
	return nil
})

func TestCharge_stockUpdated(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	req := exampleRequest(t)

	authorizer := authorizerFunc(func(context.Context, transaction.Authorization) error {
		return nil
	})

	calls := 0
	var gotID uuid.UUID
	var gotItems []transaction.Item

	updater := stockUpdaterFunc(func(ctx context.Context, id uuid.UUID, items []transaction.Item) error {
		calls++
		gotID = id
		gotItems = items

		assert.Equal(t, transaction.StatusApproved, repo.byKey[req.IdempotencyKey].Status)

		deadline, ok := ctx.Deadline()
		assert.True(t, ok)
		assert.WithinDuration(t, time.Now().Add(2*time.Second), deadline, time.Second)

		return nil
	})

	service := transaction.NewService(repo, bank1Only(authorizer), discardLogger, updater)

	tx, created, err := service.Charge(t.Context(), req)

	require.NoError(t, err)
	assert.True(t, created)
	assert.Equal(t, transaction.StatusApproved, tx.Status)
	assert.Equal(t, 1, calls)
	assert.Equal(t, tx.ID, gotID)
	assert.Equal(t, req.Items, gotItems)
}

func TestCharge_stockNotUpdatedWhenDeclined(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()

	authorizer := authorizerFunc(func(context.Context, transaction.Authorization) error {
		return transaction.ErrBankDeclined
	})

	calls := 0
	updater := stockUpdaterFunc(func(context.Context, uuid.UUID, []transaction.Item) error {
		calls++
		return nil
	})

	service := transaction.NewService(repo, bank1Only(authorizer), discardLogger, updater)

	tx, created, err := service.Charge(t.Context(), exampleRequest(t))

	require.NoError(t, err)
	assert.True(t, created)
	assert.Equal(t, transaction.StatusDeclined, tx.Status)
	assert.Equal(t, transaction.DeclineReasonIssuerDeclined, tx.DeclineReason)
	assert.Equal(t, 0, calls)
}

func TestCharge_stockNotUpdatedWhenBankUnavailable(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()

	authorizer := authorizerFunc(func(context.Context, transaction.Authorization) error {
		return errors.New("connection refused")
	})

	calls := 0
	updater := stockUpdaterFunc(func(context.Context, uuid.UUID, []transaction.Item) error {
		calls++
		return nil
	})

	service := transaction.NewService(repo, bank1Only(authorizer), discardLogger, updater)

	tx, created, err := service.Charge(t.Context(), exampleRequest(t))

	require.NoError(t, err)
	assert.True(t, created)
	assert.Equal(t, transaction.StatusDeclined, tx.Status)
	assert.Equal(t, transaction.DeclineReasonBankUnavailable, tx.DeclineReason)
	assert.Equal(t, 0, calls)
}

func TestCharge_stockUpdateFailure(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	req := exampleRequest(t)

	authorizer := authorizerFunc(func(context.Context, transaction.Authorization) error {
		return nil
	})

	calls := 0
	updater := stockUpdaterFunc(func(context.Context, uuid.UUID, []transaction.Item) error {
		calls++
		return errors.New("catalogue unavailable")
	})

	service := transaction.NewService(repo, bank1Only(authorizer), discardLogger, updater)

	tx, created, err := service.Charge(t.Context(), req)

	require.NoError(t, err)
	assert.True(t, created)
	assert.Equal(t, transaction.StatusApproved, tx.Status)
	assert.Equal(t, transaction.StatusApproved, repo.byKey[req.IdempotencyKey].Status)
	assert.Equal(t, 1, calls)
}

func TestCharge_stockUpdatedOnlyOnce(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()

	bankCalls := 0
	authorizer := authorizerFunc(func(context.Context, transaction.Authorization) error {
		bankCalls++
		return nil
	})

	stockCalls := 0
	updater := stockUpdaterFunc(func(context.Context, uuid.UUID, []transaction.Item) error {
		stockCalls++
		return nil
	})

	service := transaction.NewService(repo, bank1Only(authorizer), discardLogger, updater)

	req := exampleRequest(t)

	first, created, err := service.Charge(t.Context(), req)
	require.NoError(t, err)
	assert.True(t, created)

	again, created, err := service.Charge(t.Context(), req)
	require.NoError(t, err)

	assert.False(t, created)
	assert.Equal(t, first, again)
	assert.Equal(t, 1, bankCalls)
	assert.Equal(t, 1, stockCalls)
}
func TestList(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	repo.list = []transaction.Transaction{{ID: uuid.NewV7(), Amount: 1299, Status: transaction.StatusApproved}}

	list, err := transaction.NewService(repo, nil, discardLogger, noopStockUpdater).List(t.Context())

	require.NoError(t, err)
	assert.Equal(t, repo.list, list)
}

func TestList_repositoryError(t *testing.T) {
	t.Parallel()

	repo := newFakeRepository()
	repo.listErr = errors.New("database is down")

	_, err := transaction.NewService(repo, nil, discardLogger, noopStockUpdater).List(t.Context())

	assert.ErrorIs(t, err, repo.listErr)
}
