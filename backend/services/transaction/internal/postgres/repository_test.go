package postgres_test

import (
	"context"
	"os"
	"sync"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"sevenpay/backend/services/transaction/internal/postgres"
	"sevenpay/backend/services/transaction/internal/transaction"
)

// newRepository connects to the database in TEST_DATABASE_URL.
// Without it the test is skipped.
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

// newTestArticle creates an isolated article for stock tests.
func newTestArticle(
	t *testing.T,
	pool *pgxpool.Pool,
	quantity int,
) string {
	t.Helper()

	code := "test-" + uuid.New().String()

	var categoryID int

	err := pool.QueryRow(t.Context(), `
		INSERT INTO catalogue.category (name)
		VALUES ($1)
		RETURNING category_id`,
		code,
	).Scan(&categoryID)

	require.NoError(t, err)

	t.Cleanup(func() {
		_, err := pool.Exec(context.Background(), `
			DELETE FROM catalogue.category
			WHERE category_id = $1`,
			categoryID,
		)
		assert.NoError(t, err)
	})

	var articleID int

	err = pool.QueryRow(t.Context(), `
		INSERT INTO catalogue.article
			(category_id, code, name, price, available_quantity)
		VALUES ($1, $2, $3, 4.33, $4)
		RETURNING article_id`,
		categoryID,
		code,
		"Test article",
		quantity,
	).Scan(&articleID)

	require.NoError(t, err)

	t.Cleanup(func() {
		_, err := pool.Exec(context.Background(), `
			DELETE FROM catalogue.article
			WHERE article_id = $1`,
			articleID,
		)
		assert.NoError(t, err)
	})

	return code
}

// newPendingTransaction creates a transaction request for a test article.
func newPendingTransaction(
	t *testing.T,
	pool *pgxpool.Pool,
	code string,
) transaction.PendingTransaction {
	t.Helper()

	key := uuid.New()

	t.Cleanup(func() {
		_, err := pool.Exec(context.Background(), `
			DELETE FROM transaction.transaction_item
			WHERE transaction_id IN (
				SELECT id
				FROM transaction.transactions
				WHERE idempotency_key = $1
			)`,
			key,
		)
		assert.NoError(t, err)

		_, err = pool.Exec(context.Background(), `
			DELETE FROM transaction.transactions
			WHERE idempotency_key = $1`,
			key,
		)
		assert.NoError(t, err)
	})

	return transaction.PendingTransaction{
		IdempotencyKey: key,
		MerchantID:     7,
		Amount:         1299,
		Bank:           transaction.Bank1,
		CardLast4:      "6173",
		Items: []transaction.Item{
			{
				Code:      code,
				UnitPrice: 433,
				Quantity:  3,
			},
		},
	}
}

// articleStock returns the physical stock stored in the catalogue.
func articleStock(
	t *testing.T,
	pool *pgxpool.Pool,
	code string,
) int {
	t.Helper()

	var stock int

	err := pool.QueryRow(t.Context(), `
		SELECT available_quantity
		FROM catalogue.article
		WHERE code = $1`,
		code,
	).Scan(&stock)

	require.NoError(t, err)

	return stock
}

// reservedStock returns the quantities reserved by pending transactions.
func reservedStock(
	t *testing.T,
	pool *pgxpool.Pool,
	code string,
) int {
	t.Helper()

	var reserved int

	err := pool.QueryRow(t.Context(), `
		SELECT COALESCE(SUM(ti.quantity), 0)
		FROM transaction.transaction_item ti
		JOIN transaction.transactions t
			ON t.id = ti.transaction_id
		JOIN catalogue.article a
			ON a.article_id = ti.article_id
		WHERE a.code = $1
		  AND t.status = 'pending'`,
		code,
	).Scan(&reserved)

	require.NoError(t, err)

	return reserved
}

func TestCreateOrGet(t *testing.T) {
	t.Parallel()

	repo, pool := newRepository(t)
	code := newTestArticle(t, pool, 10)
	pending := newPendingTransaction(t, pool, code)

	tx, created, err := repo.CreateOrGet(t.Context(), pending)

	require.NoError(t, err)
	assert.True(t, created)
	assert.Equal(t, transaction.Amount(1299), tx.Amount)
	assert.Equal(t, transaction.StatusPending, tx.Status)
	assert.Equal(t, transaction.Bank1, tx.Bank)
	assert.Equal(t, "6173", tx.CardLast4)
	assert.Equal(t, 7, tx.MerchantID)

	assert.Equal(t, 10, articleStock(t, pool, code))
	assert.Equal(t, 3, reservedStock(t, pool, code))

	again, created, err := repo.CreateOrGet(t.Context(), pending)

	require.NoError(t, err)
	assert.False(t, created)
	assert.Equal(t, tx.ID, again.ID)
	assert.Equal(t, 10, articleStock(t, pool, code))
	assert.Equal(t, 3, reservedStock(t, pool, code))
}

func TestCreateOrGet_concurrentSameKey(t *testing.T) {
	t.Parallel()

	repo, pool := newRepository(t)
	code := newTestArticle(t, pool, 10)
	pending := newPendingTransaction(t, pool, code)

	const requests = 10

	var (
		wg      sync.WaitGroup
		ids     [requests]uuid.UUID
		created [requests]bool
		errs    [requests]error
	)

	for i := range requests {
		wg.Go(func() {
			tx, isCreated, err := repo.CreateOrGet(
				t.Context(),
				pending,
			)

			ids[i], created[i], errs[i] = tx.ID, isCreated, err
		})
	}

	wg.Wait()

	stored := 0

	for i := range requests {
		require.NoError(t, errs[i])
		assert.Equal(t, ids[0], ids[i])

		if created[i] {
			stored++
		}
	}

	assert.Equal(t, 1, stored)
	assert.Equal(t, 10, articleStock(t, pool, code))
	assert.Equal(t, 3, reservedStock(t, pool, code))
}

func TestCreateOrGet_insufficientStock(t *testing.T) {
	t.Parallel()

	repo, pool := newRepository(t)
	code := newTestArticle(t, pool, 2)
	pending := newPendingTransaction(t, pool, code)

	_, created, err := repo.CreateOrGet(t.Context(), pending)

	require.ErrorIs(t, err, transaction.ErrInsufficientStock)
	assert.False(t, created)
	assert.Equal(t, 2, articleStock(t, pool, code))
	assert.Zero(t, reservedStock(t, pool, code))

	var count int

	err = pool.QueryRow(t.Context(), `
		SELECT COUNT(*)
		FROM transaction.transactions
		WHERE idempotency_key = $1`,
		pending.IdempotencyKey,
	).Scan(&count)

	require.NoError(t, err)
	assert.Zero(t, count)
}

func TestCreateOrGet_reservedStock(t *testing.T) {
	t.Parallel()

	repo, pool := newRepository(t)
	code := newTestArticle(t, pool, 5)

	first := newPendingTransaction(t, pool, code)
	second := newPendingTransaction(t, pool, code)

	_, created, err := repo.CreateOrGet(t.Context(), first)

	require.NoError(t, err)
	assert.True(t, created)

	_, created, err = repo.CreateOrGet(t.Context(), second)

	require.ErrorIs(t, err, transaction.ErrInsufficientStock)
	assert.False(t, created)
	assert.Equal(t, 5, articleStock(t, pool, code))
	assert.Equal(t, 3, reservedStock(t, pool, code))
}

func TestCreateOrGet_concurrentStock(t *testing.T) {
	t.Parallel()

	repo, pool := newRepository(t)
	code := newTestArticle(t, pool, 5)

	requests := []transaction.PendingTransaction{
		newPendingTransaction(t, pool, code),
		newPendingTransaction(t, pool, code),
	}

	var wg sync.WaitGroup
	var created [2]bool
	var errs [2]error

	for i := range requests {
		wg.Go(func() {
			_, created[i], errs[i] = repo.CreateOrGet(
				t.Context(),
				requests[i],
			)
		})
	}

	wg.Wait()

	successful := 0
	rejected := 0

	for i := range requests {
		if errs[i] == nil {
			assert.True(t, created[i])
			successful++
		} else {
			assert.ErrorIs(t, errs[i], transaction.ErrInsufficientStock)
			assert.False(t, created[i])
			rejected++
		}
	}

	assert.Equal(t, 1, successful)
	assert.Equal(t, 1, rejected)
	assert.Equal(t, 5, articleStock(t, pool, code))
	assert.Equal(t, 3, reservedStock(t, pool, code))
}

func TestCreateOrGet_invalidPrice(t *testing.T) {
	t.Parallel()

	repo, pool := newRepository(t)
	code := newTestArticle(t, pool, 10)
	pending := newPendingTransaction(t, pool, code)

	pending.Items[0].UnitPrice = 100
	pending.Amount = 300

	_, created, err := repo.CreateOrGet(t.Context(), pending)

	var verr *transaction.ValidationError

	require.ErrorAs(t, err, &verr)
	assert.Equal(t, "items.unitPrice", verr.Field)
	assert.Equal(t, "invalid", verr.Code)
	assert.False(t, created)
	assert.Equal(t, 10, articleStock(t, pool, code))
	assert.Zero(t, reservedStock(t, pool, code))
}

func TestCreateOrGet_duplicateItems(t *testing.T) {
	t.Parallel()

	repo, pool := newRepository(t)
	code := newTestArticle(t, pool, 10)
	pending := newPendingTransaction(t, pool, code)

	pending.Items = []transaction.Item{
		{Code: code, UnitPrice: 433, Quantity: 3},
		{Code: code, UnitPrice: 433, Quantity: 2},
	}
	pending.Amount = 2165

	tx, created, err := repo.CreateOrGet(t.Context(), pending)

	require.NoError(t, err)
	assert.True(t, created)
	assert.Equal(t, 5, reservedStock(t, pool, code))

	_, err = repo.Approve(t.Context(), tx.ID)

	require.NoError(t, err)
	assert.Equal(t, 5, articleStock(t, pool, code))
	assert.Zero(t, reservedStock(t, pool, code))
}

func TestCreateOrGet_rollback(t *testing.T) {
	t.Parallel()

	repo, pool := newRepository(t)

	firstCode := newTestArticle(t, pool, 10)
	secondCode := newTestArticle(t, pool, 10)

	if firstCode > secondCode {
		firstCode, secondCode = secondCode, firstCode
	}

	pending := newPendingTransaction(t, pool, firstCode)

	pending.Items = []transaction.Item{
		{Code: firstCode, UnitPrice: 433, Quantity: 3},
		{Code: secondCode, UnitPrice: 433, Quantity: 11},
	}
	pending.Amount = 6062

	_, created, err := repo.CreateOrGet(t.Context(), pending)

	require.ErrorIs(t, err, transaction.ErrInsufficientStock)
	assert.False(t, created)

	assert.Equal(t, 10, articleStock(t, pool, firstCode))
	assert.Equal(t, 10, articleStock(t, pool, secondCode))
	assert.Zero(t, reservedStock(t, pool, firstCode))
	assert.Zero(t, reservedStock(t, pool, secondCode))
}

func TestApprove(t *testing.T) {
	t.Parallel()

	repo, pool := newRepository(t)
	code := newTestArticle(t, pool, 10)
	pending := newPendingTransaction(t, pool, code)

	tx, _, err := repo.CreateOrGet(t.Context(), pending)

	require.NoError(t, err)
	assert.Equal(t, 10, articleStock(t, pool, code))
	assert.Equal(t, 3, reservedStock(t, pool, code))

	approved, err := repo.Approve(t.Context(), tx.ID)

	require.NoError(t, err)
	assert.Equal(t, tx.ID, approved.ID)
	assert.Equal(t, transaction.StatusApproved, approved.Status)
	assert.Equal(t, 7, articleStock(t, pool, code))
	assert.Zero(t, reservedStock(t, pool, code))

	_, err = repo.Approve(t.Context(), tx.ID)

	require.Error(t, err)
	assert.Equal(t, 7, articleStock(t, pool, code))

	again, created, err := repo.CreateOrGet(t.Context(), pending)

	require.NoError(t, err)
	assert.False(t, created)
	assert.Equal(t, approved.ID, again.ID)
	assert.Equal(t, transaction.StatusApproved, again.Status)
	assert.Equal(t, 7, articleStock(t, pool, code))
	assert.Zero(t, reservedStock(t, pool, code))
}

func TestDecline(t *testing.T) {
	t.Parallel()

	repo, pool := newRepository(t)
	code := newTestArticle(t, pool, 10)

	tx, _, err := repo.CreateOrGet(
		t.Context(),
		newPendingTransaction(t, pool, code),
	)

	require.NoError(t, err)
	assert.Empty(t, tx.DeclineReason)
	assert.Equal(t, 3, reservedStock(t, pool, code))

	declined, err := repo.Decline(
		t.Context(),
		tx.ID,
		transaction.DeclineReasonIssuerDeclined,
	)

	require.NoError(t, err)
	assert.Equal(t, tx.ID, declined.ID)
	assert.Equal(t, transaction.StatusDeclined, declined.Status)
	assert.Equal(t, transaction.DeclineReasonIssuerDeclined, declined.DeclineReason)
	assert.Equal(t, 10, articleStock(t, pool, code))
	assert.Zero(t, reservedStock(t, pool, code))

	_, err = repo.Approve(t.Context(), tx.ID)

	require.Error(t, err)
	assert.Equal(t, 10, articleStock(t, pool, code))

	_, created, err := repo.CreateOrGet(
		t.Context(),
		newPendingTransaction(t, pool, code),
	)

	require.NoError(t, err)
	assert.True(t, created)
	assert.Equal(t, 3, reservedStock(t, pool, code))
}
