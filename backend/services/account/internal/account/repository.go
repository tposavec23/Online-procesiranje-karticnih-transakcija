package account

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errUserNotFound = errors.New("user not found")
var errUsernameTaken = errors.New("username already taken")

// PostgreSQL error code for a UNIQUE constraint violation.
const uniqueViolationCode = "23505"

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == uniqueViolationCode
}

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) findByUsername(ctx context.Context, username string) (User, error) {
	var u User
	err := r.db.QueryRow(ctx, `
		SELECT user_id, first_name, last_name, username, password_hash, role, active
		FROM account.users
		WHERE username = $1`, username).
		Scan(&u.ID, &u.FirstName, &u.LastName, &u.Username, &u.PasswordHash, &u.Role, &u.Active)

	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, errUserNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("find user by username: %w", err)
	}
	return u, nil
}

func (r *UserRepository) findAll(ctx context.Context) ([]User, error) {
	rows, err := r.db.Query(ctx, `
		SELECT user_id, first_name, last_name, username, role, active
		FROM account.users
		ORDER BY username`)
	if err != nil {
		return nil, fmt.Errorf("find all users: %w", err)
	}
	defer rows.Close()

	users := make([]User, 0)
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.FirstName, &u.LastName, &u.Username, &u.Role, &u.Active); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}
	return users, nil
}

func (r *UserRepository) insert(ctx context.Context, u User) (User, error) {
	err := r.db.QueryRow(ctx, `
		INSERT INTO account.users (first_name, last_name, username, password_hash, role)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING user_id, active`,
		u.FirstName, u.LastName, u.Username, u.PasswordHash, string(u.Role)).
		Scan(&u.ID, &u.Active)

	if isUniqueViolation(err) {
		return User{}, errUsernameTaken
	}
	if err != nil {
		return User{}, fmt.Errorf("insert user: %w", err)
	}
	return u, nil
}

func (r *UserRepository) updateRole(
	ctx context.Context,
	id int,
	role Role,
	check func(adminIDs []int) error,
) (User, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return User{}, fmt.Errorf("begin update role: %w", err)
	}
	// Rollback is a no-op after a successful Commit.
	defer func() { _ = tx.Rollback(ctx) }()

	// ORDER BY keeps the lock order the same in every transaction (no deadlocks).
	rows, err := tx.Query(ctx, `
		SELECT user_id
		FROM account.users
		WHERE role = 'ADMIN' AND active = true
		ORDER BY user_id
		FOR UPDATE`)
	if err != nil {
		return User{}, fmt.Errorf("lock admins: %w", err)
	}
	adminIDs, err := pgx.CollectRows(rows, pgx.RowTo[int])
	if err != nil {
		return User{}, fmt.Errorf("read admins: %w", err)
	}

	if err := check(adminIDs); err != nil {
		return User{}, err
	}

	var u User
	err = tx.QueryRow(ctx, `
		UPDATE account.users
		SET role = $1,
		    updated_at = CURRENT_TIMESTAMP
		WHERE user_id = $2
		RETURNING user_id, first_name, last_name, username, role, active`,
		string(role), id).
		Scan(&u.ID, &u.FirstName, &u.LastName, &u.Username, &u.Role, &u.Active)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, errUserNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("update user role: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return User{}, fmt.Errorf("commit update role: %w", err)
	}
	return u, nil
}

func (r *UserRepository) update(ctx context.Context, u User) (User, error) {
	var updated User
	err := r.db.QueryRow(ctx, `
		UPDATE account.users
		SET first_name = $1,
		    last_name = $2,
		    username = $3,
		    password_hash = COALESCE(NULLIF($4, ''), password_hash),
		    updated_at = CURRENT_TIMESTAMP
		WHERE user_id = $5
		RETURNING user_id, first_name, last_name, username, role, active`,
		u.FirstName, u.LastName, u.Username, u.PasswordHash, u.ID).
		Scan(&updated.ID, &updated.FirstName, &updated.LastName, &updated.Username, &updated.Role, &updated.Active)

	if isUniqueViolation(err) {
		return User{}, errUsernameTaken
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, errUserNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("update user: %w", err)
	}
	return updated, nil
}
