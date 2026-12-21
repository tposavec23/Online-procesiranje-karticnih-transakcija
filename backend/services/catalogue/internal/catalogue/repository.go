package catalogue

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errArticleNotFound = errors.New("article not found")
var errStockUpdateFailed = errors.New("article not found or insufficient stock")

const articleQuery = `
	SELECT a.article_id,
	       a.code,
	       a.name,
	       COALESCE(a.description, ''),
	       c.name,
	       (a.price * 100)::bigint,
	       a.available_quantity
	FROM catalogue.article a
	JOIN catalogue.category c ON c.category_id = a.category_id`

// ArticleRepository reads articles from PostgreSQL.
type ArticleRepository struct {
	db *pgxpool.Pool
}

func NewArticleRepository(db *pgxpool.Pool) *ArticleRepository {
	return &ArticleRepository{db: db}
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

func (r *ArticleRepository) fetchAll(ctx context.Context, filter ArticleFilter, limit, offset int) ([]Article, error) {
	// An empty search gives the pattern %%, which matches every article.
	pattern := "%" + escapeLike(filter.Search) + "%"

	// A filter that is not set is NULL, so its condition is true for every article.
	rows, err := r.db.Query(ctx, articleQuery+`
		WHERE (a.name ILIKE $1 OR a.code ILIKE $1)
		  AND ($2::int IS NULL OR a.category_id = $2)
		  AND ($3::bigint IS NULL OR (a.price * 100)::bigint >= $3)
		  AND ($4::bigint IS NULL OR (a.price * 100)::bigint <= $4)
		  AND ($5::boolean IS NULL OR (a.available_quantity > 0) = $5)
		ORDER BY a.code
		LIMIT $6 OFFSET $7`,
		pattern, filter.CategoryID, filter.MinPrice, filter.MaxPrice, filter.InStock, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("query articles: %w", err)
	}
	defer rows.Close()

	var articles []Article
	for rows.Next() {
		a, err := scanArticle(rows)
		if err != nil {
			return nil, fmt.Errorf("scan article: %w", err)
		}
		articles = append(articles, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate articles: %w", err)
	}

	return articles, nil
}

func (r *ArticleRepository) fetchByID(ctx context.Context, id int) (Article, error) {
	a, err := scanArticle(r.db.QueryRow(ctx, articleQuery+` WHERE a.article_id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Article{}, errArticleNotFound
	}
	if err != nil {
		return Article{}, fmt.Errorf("query article %d: %w", id, err)
	}
	return a, nil
}

func scanArticle(row pgx.Row) (Article, error) {
	var a Article
	err := row.Scan(&a.ID, &a.Code, &a.Name, &a.Description, &a.Category, &a.Price, &a.AvailableQuantity)
	return a, err
}

func (r *ArticleRepository) decreaseStock(ctx context.Context, request StockUpdateRequest) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin stock update: %w", err)
	}
	defer tx.Rollback(ctx)

	result, err := tx.Exec(ctx, `
		INSERT INTO catalogue.stock_update (transaction_id)
		VALUES ($1)
		ON CONFLICT (transaction_id) DO NOTHING`, request.TransactionID)
	if err != nil {
		return fmt.Errorf("record stock update: %w", err)
	}

	if result.RowsAffected() == 0 {
		return nil
	}

	for _, item := range request.Items {
		result, err := tx.Exec(ctx, `
			UPDATE catalogue.article
			SET available_quantity = available_quantity - $1,
			    updated_at = CURRENT_TIMESTAMP
			WHERE code = $2 AND available_quantity >= $1`,
			item.Quantity, item.Code)
		if err != nil {
			return fmt.Errorf("update stock for article %s: %w", item.Code, err)
		}

		if result.RowsAffected() == 0 {
			return fmt.Errorf("%w: %s", errStockUpdateFailed, item.Code)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit stock update: %w", err)
	}

	return nil
}
