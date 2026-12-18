// Package postgres stores transactions in the transaction schema of PostgreSQL.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sevenpay/backend/services/transaction/internal/transaction"
)

const columns = `id, merchant_id, (amount * 100)::bigint, status, coalesce(decline_reason, ''), bank, card_last4,
	created_at, updated_at`

// TransactionRepository implements transaction.Repository.
// It is safe for concurrent use.
type TransactionRepository struct {
	pool *pgxpool.Pool
}

var _ transaction.Repository = (*TransactionRepository)(nil)

// NewTransactionRepository returns a repository that runs its queries on pool.
func NewTransactionRepository(pool *pgxpool.Pool) *TransactionRepository {
	return &TransactionRepository{pool: pool}
}

// CreateOrGet stores a pending transaction and reserves its items.
// Repeated requests do not create additional reservations.
func (r *TransactionRepository) CreateOrGet(
	ctx context.Context,
	t transaction.PendingTransaction,
) (transaction.Transaction, bool, error) {
	dbTx, err := r.pool.Begin(ctx)
	if err != nil {
		return transaction.Transaction{}, false, fmt.Errorf("begin transaction: %w", err)
	}
	defer dbTx.Rollback(context.WithoutCancel(ctx))

	row := dbTx.QueryRow(ctx, `
		INSERT INTO transaction.transactions
			(merchant_id, idempotency_key, amount, bank, card_last4)
		VALUES ($1, $2, $3::numeric / 100, $4, $5)
		ON CONFLICT (idempotency_key) DO NOTHING
		RETURNING `+columns,
		t.MerchantID, t.IdempotencyKey, t.Amount, t.Bank, t.CardLast4)

	tx, err := scanTransaction(row)

	if errors.Is(err, pgx.ErrNoRows) {
		row = dbTx.QueryRow(ctx, `
			SELECT `+columns+`
			FROM transaction.transactions
			WHERE idempotency_key = $1
			  AND merchant_id = $2`,
			t.IdempotencyKey, t.MerchantID)

		tx, err = scanTransaction(row)
		if err != nil {
			return transaction.Transaction{}, false,
				fmt.Errorf("select existing transaction: %w", err)
		}

		if err := dbTx.Commit(ctx); err != nil {
			return transaction.Transaction{}, false, fmt.Errorf("commit: %w", err)
		}

		return tx, false, nil
	}

	if err != nil {
		return transaction.Transaction{}, false,
			fmt.Errorf("insert transaction: %w", err)
	}

	if err := reserveItems(ctx, dbTx, tx.ID, t.Items); err != nil {
		return transaction.Transaction{}, false, err
	}

	if err := dbTx.Commit(ctx); err != nil {
		return transaction.Transaction{}, false, fmt.Errorf("commit: %w", err)
	}

	return tx, true, nil
}

// reserveItems validates article prices, checks available stock
// and stores reservations.
func reserveItems(
	ctx context.Context,
	dbTx pgx.Tx,
	transactionID uuid.UUID,
	items []transaction.Item,
) error {
	if len(items) == 0 {
		return &transaction.ValidationError{
			Field: "items",
			Code:  "required",
		}
	}

	quantities := make(map[string]int64)
	prices := make(map[string]transaction.Amount)

	for _, item := range items {
		if item.Code == "" || item.Quantity < 1 ||
			item.UnitPrice < 1 ||
			item.Quantity > 2147483647-quantities[item.Code] {
			return &transaction.ValidationError{
				Field: "items",
				Code:  "invalid",
			}
		}

		// Repeated entries for the same article must have the same price.
		if price, exists := prices[item.Code]; exists &&
			price != item.UnitPrice {
			return &transaction.ValidationError{
				Field: "items",
				Code:  "invalid",
			}
		}

		quantities[item.Code] += item.Quantity
		prices[item.Code] = item.UnitPrice
	}

	// Lock articles in a consistent order to reduce deadlocks.
	codes := make([]string, 0, len(quantities))
	for code := range quantities {
		codes = append(codes, code)
	}
	sort.Strings(codes)

	for _, code := range codes {
		quantity := quantities[code]

		var articleID int
		var stock int64
		var actualPrice transaction.Amount

		err := dbTx.QueryRow(ctx, `
			SELECT article_id,
			       available_quantity,
			       (price * 100)::bigint
			FROM catalogue.article
			WHERE code = $1
			FOR UPDATE`, code).Scan(
			&articleID,
			&stock,
			&actualPrice,
		)

		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%w: article %s",
				transaction.ErrInsufficientStock, code)
		}

		if err != nil {
			return fmt.Errorf("lock article: %w", err)
		}

		// Validate the requested price against the current database price.
		if prices[code] != actualPrice {
			return &transaction.ValidationError{
				Field: "items.unitPrice",
				Code:  "invalid",
			}
		}

		var reserved int64

		err = dbTx.QueryRow(ctx, `
			SELECT COALESCE(SUM(ti.quantity), 0)
			FROM transaction.transaction_item ti
			JOIN transaction.transactions t
				ON t.id = ti.transaction_id
			WHERE ti.article_id = $1
			  AND t.status = 'pending'`,
			articleID).Scan(&reserved)

		if err != nil {
			return fmt.Errorf("check reserved stock: %w", err)
		}

		if quantity > stock-reserved {
			return fmt.Errorf("%w: article %s",
				transaction.ErrInsufficientStock, code)
		}

		_, err = dbTx.Exec(ctx, `
			INSERT INTO transaction.transaction_item
				(transaction_id, article_id, quantity)
			VALUES ($1, $2, $3)`,
			transactionID, articleID, quantity)

		if err != nil {
			return fmt.Errorf("reserve article: %w", err)
		}
	}

	return nil
}

// Approve deducts reserved quantities and approves the transaction atomically.
func (r *TransactionRepository) Approve(
	ctx context.Context,
	id uuid.UUID,
) (transaction.Transaction, error) {
	dbTx, err := r.pool.Begin(ctx)
	if err != nil {
		return transaction.Transaction{}, fmt.Errorf("begin transaction: %w", err)
	}
	defer dbTx.Rollback(context.WithoutCancel(ctx))

	var status transaction.Status

	err = dbTx.QueryRow(ctx, `
		SELECT status
		FROM transaction.transactions
		WHERE id = $1
		FOR UPDATE`, id).Scan(&status)

	if errors.Is(err, pgx.ErrNoRows) {
		return transaction.Transaction{},
			fmt.Errorf("transaction %s does not exist", id)
	}

	if err != nil {
		return transaction.Transaction{},
			fmt.Errorf("lock transaction: %w", err)
	}

	if status != transaction.StatusPending {
		return transaction.Transaction{},
			fmt.Errorf("transaction %s is not pending", id)
	}

	rows, err := dbTx.Query(ctx, `
		SELECT ti.article_id, ti.quantity
		FROM transaction.transaction_item ti
		JOIN catalogue.article a
			ON a.article_id = ti.article_id
		WHERE ti.transaction_id = $1
		ORDER BY a.code
		FOR UPDATE OF a`, id)

	if err != nil {
		return transaction.Transaction{},
			fmt.Errorf("load reserved items: %w", err)
	}

	type reservedItem struct {
		articleID int
		quantity  int
	}

	var items []reservedItem

	for rows.Next() {
		var item reservedItem

		if err := rows.Scan(&item.articleID, &item.quantity); err != nil {
			rows.Close()
			return transaction.Transaction{},
				fmt.Errorf("scan reserved item: %w", err)
		}

		items = append(items, item)
	}

	rows.Close()

	if err := rows.Err(); err != nil {
		return transaction.Transaction{},
			fmt.Errorf("iterate reserved items: %w", err)
	}

	if len(items) == 0 {
		return transaction.Transaction{},
			fmt.Errorf("transaction %s has no reserved items", id)
	}

	for _, item := range items {
		result, err := dbTx.Exec(ctx, `
			UPDATE catalogue.article
			SET available_quantity = available_quantity - $1,
				updated_at = CURRENT_TIMESTAMP
			WHERE article_id = $2
			  AND available_quantity >= $1`,
			item.quantity, item.articleID)

		if err != nil {
			return transaction.Transaction{},
				fmt.Errorf("update article stock: %w", err)
		}

		if result.RowsAffected() != 1 {
			return transaction.Transaction{},
				fmt.Errorf("cannot deduct reserved stock for article %d",
					item.articleID)
		}
	}

	row := dbTx.QueryRow(ctx, `
		UPDATE transaction.transactions
		SET status = 'approved', updated_at = now()
		WHERE id = $1 AND status = 'pending'
		RETURNING `+columns, id)

	tx, err := scanTransaction(row)

	if err != nil {
		return transaction.Transaction{},
			fmt.Errorf("approve transaction %s: %w", id, err)
	}

	if err := dbTx.Commit(ctx); err != nil {
		return transaction.Transaction{},
			fmt.Errorf("commit: %w", err)
	}

	return tx, nil
}

// Decline marks a transaction as declined.
// Its items no longer count as pending stock reservations.
func (r *TransactionRepository) Decline(
	ctx context.Context,
	id uuid.UUID,
	reason transaction.DeclineReason,
) (transaction.Transaction, error) {
	row := r.pool.QueryRow(ctx, `
		UPDATE transaction.transactions
		SET status = 'declined',
			decline_reason = $2,
			updated_at = now()
		WHERE id = $1 AND status = 'pending'
		RETURNING `+columns,
		id, reason)

	tx, err := scanTransaction(row)

	if errors.Is(err, pgx.ErrNoRows) {
		return transaction.Transaction{},
			fmt.Errorf("transaction %s is not pending", id)
	}

	if err != nil {
		return transaction.Transaction{},
			fmt.Errorf("update transaction %s: %w", id, err)
	}

	return tx, nil
}

func scanTransaction(row pgx.Row) (transaction.Transaction, error) {
	var tx transaction.Transaction

	err := row.Scan(
		&tx.ID,
		&tx.MerchantID,
		&tx.Amount,
		&tx.Status,
		&tx.DeclineReason,
		&tx.Bank,
		&tx.CardLast4,
		&tx.CreatedAt,
		&tx.UpdatedAt,
	)

	return tx, err
}
