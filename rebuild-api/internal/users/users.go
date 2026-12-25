// Package users stores user accounts.
package users

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound   = errors.New("user not found")
	ErrEmailTaken = errors.New("email already registered")
)

const uniqueViolation = "23505"

type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	Timezone     string
	CreatedAt    time.Time
}

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// Create adds a user. timezone must be valid (see ValidTimezone).
func (r *Repository) Create(ctx context.Context, email, passwordHash, timezone string) (User, error) {
	u, err := scan(r.pool.QueryRow(ctx,
		`INSERT INTO users (email, password_hash, timezone) VALUES ($1, $2, $3)
		 RETURNING `+userColumns, email, passwordHash, timezone))
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
		return User{}, ErrEmailTaken
	}
	return u, err
}

func (r *Repository) ByEmail(ctx context.Context, email string) (User, error) {
	return scan(r.pool.QueryRow(ctx,
		`SELECT `+userColumns+` FROM users WHERE email = $1`, email))
}

func (r *Repository) ByID(ctx context.Context, id uuid.UUID) (User, error) {
	return scan(r.pool.QueryRow(ctx,
		`SELECT `+userColumns+` FROM users WHERE id = $1`, id))
}

// SetTimezone changes the user's time zone. timezone must be valid.
func (r *Repository) SetTimezone(ctx context.Context, id uuid.UUID, timezone string) error {
	tag, err := r.pool.Exec(ctx, `UPDATE users SET timezone = $2 WHERE id = $1`, id, timezone)
	if err != nil {
		return fmt.Errorf("set timezone: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

const userColumns = `id, email, password_hash, timezone, created_at`

func scan(row pgx.Row) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Timezone, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("query user: %w", err)
	}
	return u, nil
}
