// Package postgres stores transactions in the transaction schema of PostgreSQL.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sevenpay/backend/services/transaction/internal/transaction"
)

const columns = `id, merchant_id, idempotency_key, (amount * 100)::bigint, status, coalesce(decline_reason, ''),
	coalesce(bank, ''), card_last4, created_at, updated_at`

// TransactionRepository implements transaction.Repository. It is safe for concurrent use.
type TransactionRepository struct {
	pool *pgxpool.Pool
}

var _ transaction.Repository = (*TransactionRepository)(nil)

// NewTransactionRepository returns a repository that runs its queries on pool. The caller closes the pool.
func NewTransactionRepository(pool *pgxpool.Pool) *TransactionRepository {
	return &TransactionRepository{pool: pool}
}

// CreateOrGet implements transaction.Repository. Two requests with the same key store one transaction: the unique
// idempotency key lets only one insert through, and the other reads the stored row.
func (r *TransactionRepository) CreateOrGet(
	ctx context.Context,
	t transaction.PendingTransaction,
) (transaction.Transaction, bool, error) {
	row := r.pool.QueryRow(ctx, `
		INSERT INTO transaction.transactions (merchant_id, idempotency_key, amount, bank, card_last4)
		VALUES ($1, $2, $3::numeric / 100, NULLIF($4, ''), $5)
		ON CONFLICT (idempotency_key) DO NOTHING
		RETURNING `+columns,
		t.MerchantID, t.IdempotencyKey, t.Amount, t.Bank, t.CardLast4)
	tx, err := scanTransaction(row)
	if err == nil {
		return tx, true, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return transaction.Transaction{}, false, fmt.Errorf("insert transaction: %w", err)
	}

	row = r.pool.QueryRow(ctx, `SELECT `+columns+` FROM transaction.transactions WHERE idempotency_key = $1`,
		t.IdempotencyKey)
	tx, err = scanTransaction(row)
	if err != nil {
		return transaction.Transaction{}, false, fmt.Errorf("select transaction by idempotency key: %w", err)
	}

	return tx, false, nil
}

// Approve implements transaction.Repository. It returns an error if the transaction is not pending.
func (r *TransactionRepository) Approve(ctx context.Context, id uuid.UUID) (transaction.Transaction, error) {
	row := r.pool.QueryRow(ctx, `
		UPDATE transaction.transactions SET status = 'approved', updated_at = now()
		WHERE id = $1 AND status = 'pending'
		RETURNING `+columns,
		id)
	tx, err := scanTransaction(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return transaction.Transaction{}, fmt.Errorf("transaction %s is not pending", id)
	}
	if err != nil {
		return transaction.Transaction{}, fmt.Errorf("update transaction %s: %w", id, err)
	}

	return tx, nil
}

// Decline implements transaction.Repository. It returns an error if the transaction is not pending.
func (r *TransactionRepository) Decline(
	ctx context.Context,
	id uuid.UUID,
	reason transaction.DeclineReason,
) (transaction.Transaction, error) {
	row := r.pool.QueryRow(ctx, `
		UPDATE transaction.transactions SET status = 'declined', decline_reason = $2, updated_at = now()
		WHERE id = $1 AND status = 'pending'
		RETURNING `+columns,
		id, reason)
	tx, err := scanTransaction(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return transaction.Transaction{}, fmt.Errorf("transaction %s is not pending", id)
	}
	if err != nil {
		return transaction.Transaction{}, fmt.Errorf("update transaction %s: %w", id, err)
	}

	return tx, nil
}

// SalesTotal implements transaction.Repository.
func (r *TransactionRepository) SalesTotal(ctx context.Context, from, to time.Time) (transaction.SalesTotal, error) {
	var total transaction.SalesTotal
	err := r.pool.QueryRow(ctx, `
		SELECT coalesce((sum(amount) FILTER (WHERE status = 'approved') * 100)::bigint, 0),
		       count(*) FILTER (WHERE status = 'approved'),
		       count(*) FILTER (WHERE status = 'declined')
		FROM transaction.transactions
		WHERE created_at >= $1 AND created_at < $2`,
		from, to).Scan(&total.Total, &total.ApprovedCount, &total.DeclinedCount)
	if err != nil {
		return transaction.SalesTotal{}, fmt.Errorf("sum transactions: %w", err)
	}

	return total, nil
}

// List returns the transactions of all merchants, the newest first. The id, a UUIDv7, orders transactions created
// at the same time.
func (r *TransactionRepository) List(ctx context.Context) ([]transaction.Transaction, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+columns+` FROM transaction.transactions
		ORDER BY created_at DESC, id DESC`)
	if err != nil {
		return nil, fmt.Errorf("select transactions: %w", err)
	}
	transactions, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (transaction.Transaction, error) {
		return scanTransaction(row)
	})
	if err != nil {
		return nil, fmt.Errorf("read transactions: %w", err)
	}

	return transactions, nil
}

// Get returns the transaction with the id, of any merchant. It returns transaction.ErrNotFound if there is none.
func (r *TransactionRepository) Get(ctx context.Context, id uuid.UUID) (transaction.Transaction, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+columns+` FROM transaction.transactions WHERE id = $1`, id)
	tx, err := scanTransaction(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return transaction.Transaction{}, transaction.ErrNotFound
	}
	if err != nil {
		return transaction.Transaction{}, fmt.Errorf("select transaction %s: %w", id, err)
	}

	return tx, nil
}

func scanTransaction(row pgx.Row) (transaction.Transaction, error) {
	var tx transaction.Transaction
	err := row.Scan(&tx.ID, &tx.MerchantID, &tx.IdempotencyKey, &tx.Amount, &tx.Status, &tx.DeclineReason, &tx.Bank,
		&tx.CardLast4, &tx.CreatedAt, &tx.UpdatedAt)

	return tx, err
}
