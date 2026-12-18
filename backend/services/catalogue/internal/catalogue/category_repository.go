package catalogue

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errCategoryNotFound = errors.New("category not found")
var errCategoryNameTaken = errors.New("category name is taken")
var errCategoryInUse = errors.New("category has articles")

const (
	pgUniqueViolation     = "23505"
	pgForeignKeyViolation = "23503"
)

func pgErrorCode(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	return ""
}

const categoryQuery = `
	SELECT category_id, name, COALESCE(description, '')
	FROM catalogue.category`

// CategoryRepository reads and writes categories in PostgreSQL.
type CategoryRepository struct {
	db *pgxpool.Pool
}

func NewCategoryRepository(db *pgxpool.Pool) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func scanCategory(row pgx.Row) (Category, error) {
	var c Category
	err := row.Scan(&c.ID, &c.Name, &c.Description)
	return c, err
}

func (r *CategoryRepository) fetchAll(ctx context.Context) ([]Category, error) {
	rows, err := r.db.Query(ctx, categoryQuery+` ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("query categories: %w", err)
	}
	defer rows.Close()

	categories := []Category{} // empty list instead of nil, so JSON is [] and not null
	for rows.Next() {
		c, err := scanCategory(rows)
		if err != nil {
			return nil, fmt.Errorf("scan category: %w", err)
		}
		categories = append(categories, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate categories: %w", err)
	}

	return categories, nil
}

func (r *CategoryRepository) fetchByID(ctx context.Context, id int) (Category, error) {
	c, err := scanCategory(r.db.QueryRow(ctx, categoryQuery+` WHERE category_id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Category{}, errCategoryNotFound
	}
	if err != nil {
		return Category{}, fmt.Errorf("query category %d: %w", id, err)
	}
	return c, nil
}

// create saves a new category. An empty description is stored as NULL.
func (r *CategoryRepository) create(ctx context.Context, name, description string) (Category, error) {
	c, err := scanCategory(r.db.QueryRow(ctx, `
		INSERT INTO catalogue.category (name, description)
		VALUES ($1, NULLIF($2::text, ''))
		RETURNING category_id, name, COALESCE(description, '')`, name, description))

	if pgErrorCode(err) == pgUniqueViolation {
		return Category{}, errCategoryNameTaken
	}
	if err != nil {
		return Category{}, fmt.Errorf("insert category: %w", err)
	}
	return c, nil
}

func (r *CategoryRepository) update(ctx context.Context, id int, name, description string) (Category, error) {
	c, err := scanCategory(r.db.QueryRow(ctx, `
		UPDATE catalogue.category
		SET name = $2, description = NULLIF($3::text, '')
		WHERE category_id = $1
		RETURNING category_id, name, COALESCE(description, '')`, id, name, description))

	if errors.Is(err, pgx.ErrNoRows) {
		return Category{}, errCategoryNotFound
	}
	if pgErrorCode(err) == pgUniqueViolation {
		return Category{}, errCategoryNameTaken
	}
	if err != nil {
		return Category{}, fmt.Errorf("update category %d: %w", id, err)
	}
	return c, nil
}

func (r *CategoryRepository) remove(ctx context.Context, id int) error {
	result, err := r.db.Exec(ctx, `DELETE FROM catalogue.category WHERE category_id = $1`, id)

	if pgErrorCode(err) == pgForeignKeyViolation {
		return errCategoryInUse
	}
	if err != nil {
		return fmt.Errorf("delete category %d: %w", id, err)
	}
	if result.RowsAffected() == 0 {
		return errCategoryNotFound
	}
	return nil
}
