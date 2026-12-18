package catalogue

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	errArticleUnavailable = errors.New("article is not available")
	errStockExceeded      = errors.New("requested quantity exceeds available stock")
	errCartItemNotFound   = errors.New("item is not in the cart")
)

// CartRepository reads and writes carts in PostgreSQL.
type CartRepository struct {
	db *pgxpool.Pool
}

func NewCartRepository(db *pgxpool.Pool) *CartRepository {
	return &CartRepository{db: db}
}

// lockAvailableStock locks the article and calculates its available
// quantity after subtracting pending transaction reservations.
func lockAvailableStock(ctx context.Context, tx pgx.Tx, articleID int) (int, error) {
	var stock int

	err := tx.QueryRow(ctx, `
		SELECT available_quantity
		FROM catalogue.article
		WHERE article_id = $1
		FOR UPDATE`, articleID).Scan(&stock)
	if err != nil {
		return 0, err
	}

	var reserved int64

	err = tx.QueryRow(ctx, `
		SELECT COALESCE(SUM(ti.quantity), 0)
		FROM transaction.transaction_item ti
		JOIN transaction.transactions t
			ON t.id = ti.transaction_id
		WHERE ti.article_id = $1
		  AND t.status = 'pending'`, articleID).Scan(&reserved)
	if err != nil {
		return 0, fmt.Errorf("check reserved stock: %w", err)
	}

	if reserved >= int64(stock) {
		return 0, nil
	}

	return stock - int(reserved), nil
}

// addItem adds an article to the user's cart and creates the cart if the user
// has none. The article row is locked while the transaction runs, so the stock
// cannot change between the checks and the insert.
func (r *CartRepository) addItem(ctx context.Context, userID, articleID, quantity int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	stock, err := lockAvailableStock(ctx, tx, articleID)
	if errors.Is(err, pgx.ErrNoRows) {
		return errArticleNotFound
	}
	if err != nil {
		return fmt.Errorf("check article %d: %w", articleID, err)
	}
	if stock < 1 {
		return errArticleUnavailable
	}

	var cartID int
	err = tx.QueryRow(ctx, `
		INSERT INTO catalogue.cart (user_id)
		VALUES ($1)
		ON CONFLICT (user_id)
		DO UPDATE SET updated_at = CURRENT_TIMESTAMP
		RETURNING cart_id`, userID).Scan(&cartID)
	if err != nil {
		return fmt.Errorf("get cart: %w", err)
	}

	var inCart int
	err = tx.QueryRow(ctx, `
		SELECT COALESCE(SUM(quantity), 0)
		FROM catalogue.cart_item
		WHERE cart_id = $1 AND article_id = $2`, cartID, articleID).Scan(&inCart)
	if err != nil {
		return fmt.Errorf("check cart quantity: %w", err)
	}
	if inCart > stock || quantity > stock-inCart {
		return errStockExceeded
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO catalogue.cart_item (cart_id, article_id, quantity)
		VALUES ($1, $2, $3)
		ON CONFLICT (cart_id, article_id)
		DO UPDATE SET quantity = catalogue.cart_item.quantity + EXCLUDED.quantity`,
		cartID, articleID, quantity)
	if err != nil {
		return fmt.Errorf("save cart item: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

// fetchByUser returns the user's cart, or an empty cart if there is none.
// Prices are read from the article table, so they are always the current ones.
func (r *CartRepository) fetchByUser(ctx context.Context, userID int) (Cart, error) {
	rows, err := r.db.Query(ctx, `
		SELECT a.article_id, a.code, a.name, ci.quantity, (a.price * 100)::bigint
		FROM catalogue.cart c
		JOIN catalogue.cart_item ci ON ci.cart_id = c.cart_id
		JOIN catalogue.article a ON a.article_id = ci.article_id
		WHERE c.user_id = $1
		ORDER BY ci.added_at, ci.cart_item_id`, userID)
	if err != nil {
		return Cart{}, fmt.Errorf("query cart items: %w", err)
	}
	defer rows.Close()

	cart := Cart{Items: []CartItem{}}
	for rows.Next() {
		var item CartItem
		if err := rows.Scan(&item.ArticleID, &item.Code, &item.Name, &item.Quantity, &item.UnitPrice); err != nil {
			return Cart{}, fmt.Errorf("scan cart item: %w", err)
		}
		cart.Items = append(cart.Items, item)
	}
	if err := rows.Err(); err != nil {
		return Cart{}, fmt.Errorf("iterate cart items: %w", err)
	}

	return cart, nil
}

// removeItem removes one article from the user's cart. The user id is part of
// the query, so a user can only remove items from their own cart.
func (r *CartRepository) removeItem(ctx context.Context, userID, articleID int) error {
	result, err := r.db.Exec(ctx, `
		WITH removed AS (
			DELETE FROM catalogue.cart_item AS ci
			USING catalogue.cart AS c
			WHERE ci.cart_id = c.cart_id
			  AND c.user_id = $1
			  AND ci.article_id = $2
			RETURNING ci.cart_id
		)
		UPDATE catalogue.cart
		SET updated_at = CURRENT_TIMESTAMP
		WHERE cart_id IN (SELECT cart_id FROM removed)`, userID, articleID)
	if err != nil {
		return fmt.Errorf("delete cart item: %w", err)
	}
	if result.RowsAffected() == 0 {
		return errCartItemNotFound
	}
	return nil
}

// clear removes all items from the user's cart and refreshes the cart's updated_at
// in the same statement. Clearing an empty cart is not an error.
func (r *CartRepository) clear(ctx context.Context, userID int) error {
	_, err := r.db.Exec(ctx, `
		WITH cleared AS (
			DELETE FROM catalogue.cart_item AS ci
			USING catalogue.cart AS c
			WHERE ci.cart_id = c.cart_id
			  AND c.user_id = $1
			RETURNING ci.cart_id
		)
		UPDATE catalogue.cart
		SET updated_at = CURRENT_TIMESTAMP
		WHERE cart_id IN (SELECT cart_id FROM cleared)`, userID)
	if err != nil {
		return fmt.Errorf("delete cart items: %w", err)
	}
	return nil
}

// setQuantity sets the quantity of an article in the user's cart and refreshes
// the cart's updated_at. Increasing the quantity above the available stock,
// including pending reservations, is refused.
func (r *CartRepository) setQuantity(ctx context.Context, userID, articleID, quantity int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	stock, err := lockAvailableStock(ctx, tx, articleID)
	if errors.Is(err, pgx.ErrNoRows) {
		return errCartItemNotFound
	}
	if err != nil {
		return fmt.Errorf("lock article %d: %w", articleID, err)
	}

	var cartID, current int
	err = tx.QueryRow(ctx, `
		SELECT ci.cart_id, ci.quantity
		FROM catalogue.cart_item AS ci
		JOIN catalogue.cart AS c ON c.cart_id = ci.cart_id
		WHERE c.user_id = $1 AND ci.article_id = $2
		FOR UPDATE OF ci`, userID, articleID).Scan(&cartID, &current)
	if errors.Is(err, pgx.ErrNoRows) {
		return errCartItemNotFound
	}
	if err != nil {
		return fmt.Errorf("read cart item: %w", err)
	}

	// Decreasing is always allowed, even if the stock dropped below what is in the cart.
	if quantity > current && quantity > stock {
		return errStockExceeded
	}

	_, err = tx.Exec(ctx, `
		UPDATE catalogue.cart_item
		SET quantity = $1
		WHERE cart_id = $2 AND article_id = $3`, quantity, cartID, articleID)
	if err != nil {
		return fmt.Errorf("update cart item: %w", err)
	}

	_, err = tx.Exec(ctx, `
		UPDATE catalogue.cart
		SET updated_at = CURRENT_TIMESTAMP
		WHERE cart_id = $1`, cartID)
	if err != nil {
		return fmt.Errorf("refresh cart: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

// findShortages returns the articles in the user's cart whose quantity
// exceeds the available stock after subtracting pending reservations.
func (r *CartRepository) findShortages(ctx context.Context, userID int) ([]StockShortage, error) {
	rows, err := r.db.Query(ctx, `
		SELECT a.article_id,
		       a.name,
		       ci.quantity,
		       stock.available_quantity
		FROM catalogue.cart c
		JOIN catalogue.cart_item ci ON ci.cart_id = c.cart_id
		JOIN catalogue.article a ON a.article_id = ci.article_id
		CROSS JOIN LATERAL (
			SELECT GREATEST(
				a.available_quantity - COALESCE((
					SELECT SUM(ti.quantity)
					FROM transaction.transaction_item ti
					JOIN transaction.transactions t
						ON t.id = ti.transaction_id
					WHERE ti.article_id = a.article_id
					  AND t.status = 'pending'
				), 0),
				0
			) AS available_quantity
		) stock
		WHERE c.user_id = $1
		  AND ci.quantity > stock.available_quantity
		ORDER BY ci.added_at, ci.cart_item_id`, userID)
	if err != nil {
		return nil, fmt.Errorf("query stock shortages: %w", err)
	}
	defer rows.Close()

	var shortages []StockShortage
	for rows.Next() {
		var s StockShortage
		if err := rows.Scan(&s.ArticleID, &s.Name, &s.Requested, &s.Available); err != nil {
			return nil, fmt.Errorf("scan stock shortage: %w", err)
		}
		shortages = append(shortages, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate stock shortages: %w", err)
	}

	return shortages, nil
}
