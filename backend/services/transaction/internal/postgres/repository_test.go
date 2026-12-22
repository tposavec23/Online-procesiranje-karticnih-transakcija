package postgres_test

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"sevenpay/backend/services/transaction/internal/postgres"
	"sevenpay/backend/services/transaction/internal/transaction"
)

// newRepository connects to the database in TEST_DATABASE_URL, which must have the transaction schema of
// backend/docker/postgres/init. Without it the test is skipped.
func newRepository(t *testing.T) (*postgres.TransactionRepository, *pgxpool.Pool) {
	t.Helper()

	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	pool, err := pgxpool.New(t.Context(), url)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	return postgres.NewTransactionRepository(pool), pool
}

// newPendingTransaction returns a transaction to store and deletes it from the database when the test ends, so test
// rows do not stay among the real ones.
func newPendingTransaction(t *testing.T, pool *pgxpool.Pool) transaction.PendingTransaction {
	t.Helper()

	key := uuid.New()
	t.Cleanup(func() {
		_, err := pool.Exec(context.Background(), `DELETE FROM transaction.transactions WHERE idempotency_key = $1`, key)
		assert.NoError(t, err)
	})

	return transaction.PendingTransaction{
		IdempotencyKey: key,
		MerchantID:     7,
		Amount:         1299,
		Bank:           transaction.Bank("bank1"),
		CardLast4:      "6173",
	}
}

func TestCreateOrGet(t *testing.T) {
	t.Parallel()

	repo, pool := newRepository(t)
	pending := newPendingTransaction(t, pool)

	tx, created, err := repo.CreateOrGet(t.Context(), pending)
	require.NoError(t, err)
	assert.True(t, created)
	assert.Equal(t, transaction.Amount(1299), tx.Amount, "12.99 in the database is 1299 cents")
	assert.Equal(t, transaction.StatusPending, tx.Status)
	assert.Equal(t, transaction.Bank("bank1"), tx.Bank)
	assert.Equal(t, "6173", tx.CardLast4)
	assert.Equal(t, 7, tx.MerchantID)

	again, created, err := repo.CreateOrGet(t.Context(), pending)

	require.NoError(t, err)
	assert.False(t, created, "the same idempotency key returns the stored transaction")
	assert.Equal(t, tx.ID, again.ID)
}

func TestCreateOrGet_concurrentSameKey(t *testing.T) {
	t.Parallel()

	repo, pool := newRepository(t)
	pending := newPendingTransaction(t, pool)

	const requests = 10
	var (
		wg      sync.WaitGroup
		ids     [requests]uuid.UUID
		created [requests]bool
		errs    [requests]error
	)
	for i := range requests {
		wg.Go(func() {
			tx, isCreated, err := repo.CreateOrGet(t.Context(), pending)
			ids[i], created[i], errs[i] = tx.ID, isCreated, err
		})
	}
	wg.Wait()

	stored := 0
	for i := range requests {
		require.NoError(t, errs[i])
		assert.Equal(t, ids[0], ids[i], "every request gets the same transaction")
		if created[i] {
			stored++
		}
	}
	assert.Equal(t, 1, stored, "only one request stores the transaction")
}

func TestApprove(t *testing.T) {
	t.Parallel()

	repo, pool := newRepository(t)
	tx, _, err := repo.CreateOrGet(t.Context(), newPendingTransaction(t, pool))
	require.NoError(t, err)

	approved, err := repo.Approve(t.Context(), tx.ID)

	require.NoError(t, err)
	assert.Equal(t, tx.ID, approved.ID)
	assert.Equal(t, transaction.StatusApproved, approved.Status)

	_, err = repo.Approve(t.Context(), tx.ID)
	require.Error(t, err, "only a pending transaction can be approved")
}

func TestDecline(t *testing.T) {
	t.Parallel()

	repo, pool := newRepository(t)
	tx, _, err := repo.CreateOrGet(t.Context(), newPendingTransaction(t, pool))
	require.NoError(t, err)
	assert.Empty(t, tx.DeclineReason, "a pending transaction has no decline reason")

	declined, err := repo.Decline(t.Context(), tx.ID, transaction.DeclineReasonIssuerDeclined)

	require.NoError(t, err)
	assert.Equal(t, tx.ID, declined.ID)
	assert.Equal(t, transaction.StatusDeclined, declined.Status)
	assert.Equal(t, transaction.DeclineReasonIssuerDeclined, declined.DeclineReason)

	_, err = repo.Approve(t.Context(), tx.ID)
	require.Error(t, err, "a declined transaction cannot be approved")
}

// TestSalesTotal does not run in parallel: it sums up the transactions of all merchants, so no other test may store
// transactions while it runs.
func TestSalesTotal(t *testing.T) {
	repo, pool := newRepository(t)
	// The period starts now by the database's clock, so the transactions stored before this test are not counted.
	dbNow := func() time.Time {
		var now time.Time
		require.NoError(t, pool.QueryRow(t.Context(), "SELECT now()").Scan(&now))
		return now
	}
	from := dbNow()
	store := func(amount transaction.Amount) uuid.UUID {
		pending := newPendingTransaction(t, pool)
		pending.Amount = amount
		tx, _, err := repo.CreateOrGet(t.Context(), pending)
		require.NoError(t, err)
		return tx.ID
	}
	_, err := repo.Approve(t.Context(), store(1299))
	require.NoError(t, err)
	_, err = repo.Approve(t.Context(), store(401))
	require.NoError(t, err)
	_, err = repo.Decline(t.Context(), store(5000), transaction.DeclineReasonIssuerDeclined)
	require.NoError(t, err)
	store(700) // stays pending
	to := dbNow().Add(time.Millisecond)

	total, err := repo.SalesTotal(t.Context(), from, to)

	require.NoError(t, err)
	assert.Equal(t, transaction.SalesTotal{Total: 1700, ApprovedCount: 2, DeclinedCount: 1}, total,
		"only approved amounts are summed; a pending transaction is in no count")

	later, err := repo.SalesTotal(t.Context(), to, to.Add(time.Hour))

	require.NoError(t, err)
	assert.Equal(t, transaction.SalesTotal{}, later, "transactions created before the period are not counted")
}

func TestList(t *testing.T) {
	repo, pool := newRepository(t)
	older, _, err := repo.CreateOrGet(t.Context(), newPendingTransaction(t, pool))
	require.NoError(t, err)
	newer, _, err := repo.CreateOrGet(t.Context(), newPendingTransaction(t, pool))
	require.NoError(t, err)

	list, err := repo.List(t.Context())

	require.NoError(t, err)
	// The database may hold other transactions, so only the order of these two is checked.
	var ids []uuid.UUID
	for _, tx := range list {
		if tx.ID == older.ID || tx.ID == newer.ID {
			ids = append(ids, tx.ID)
		}
	}
	assert.Equal(t, []uuid.UUID{newer.ID, older.ID}, ids, "the newest first")
}

func TestGet(t *testing.T) {
	repo, pool := newRepository(t)
	pending := newPendingTransaction(t, pool)
	created, _, err := repo.CreateOrGet(t.Context(), pending)
	require.NoError(t, err)

	got, err := repo.Get(t.Context(), created.ID)

	require.NoError(t, err)
	assert.Equal(t, created, got)
	assert.Equal(t, pending.IdempotencyKey, got.IdempotencyKey)

	_, err = repo.Get(t.Context(), uuid.NewV7())

	assert.ErrorIs(t, err, transaction.ErrNotFound)
}
