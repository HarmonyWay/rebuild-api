package checkins

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("no check-in for this day")

// Checkin is one user's day.
type Checkin struct {
	UserID uuid.UUID
	PlanID uuid.UUID
	Date   time.Time
	// Habits holds every habit of the plan that day and whether it was done.
	Habits    map[string]bool
	Note      string
	UpdatedAt time.Time
}

// Completed counts the habits done.
func (c Checkin) Completed() int {
	n := 0
	for _, done := range c.Habits {
		if done {
			n++
		}
	}
	return n
}

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// Save stores today's check-in, replacing an earlier one that day. It fails
// with ErrDayClosed if the user has a check-in on a later day. Saves of one
// user run one at a time under a lock on their users row, so a slow request
// for an earlier day cannot land after a later day was checked in.
func (r *Repository) Save(ctx context.Context, c Checkin) (Checkin, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Checkin{}, fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // a no-op after Commit

	var exists bool
	if err := tx.QueryRow(ctx, `SELECT true FROM users WHERE id = $1 FOR UPDATE`, c.UserID).Scan(&exists); err != nil {
		return Checkin{}, fmt.Errorf("lock user: %w", err)
	}
	var later bool
	err = tx.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM checkins WHERE user_id = $1 AND checkin_date > $2)`,
		c.UserID, c.Date).Scan(&later)
	if err != nil {
		return Checkin{}, fmt.Errorf("check later check-ins: %w", err)
	}
	if later {
		return Checkin{}, ErrDayClosed
	}
	if c, err = upsert(ctx, tx, c); err != nil {
		return Checkin{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Checkin{}, fmt.Errorf("commit: %w", err)
	}
	return c, nil
}

// Upsert writes a check-in for any day without the checks of Save; for
// building history in tests and data fixes.
func (r *Repository) Upsert(ctx context.Context, c Checkin) (Checkin, error) {
	return upsert(ctx, r.pool, c)
}

func upsert(ctx context.Context, q interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}, c Checkin) (Checkin, error) {
	habits, err := json.Marshal(c.Habits)
	if err != nil {
		return Checkin{}, fmt.Errorf("encode habits: %w", err)
	}
	err = q.QueryRow(ctx,
		`INSERT INTO checkins (user_id, plan_id, checkin_date, completed_habits, completed_count, note)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 ON CONFLICT (user_id, checkin_date) DO UPDATE SET
		     plan_id = EXCLUDED.plan_id, completed_habits = EXCLUDED.completed_habits,
		     completed_count = EXCLUDED.completed_count, note = EXCLUDED.note
		 RETURNING updated_at`,
		c.UserID, c.PlanID, c.Date, habits, c.Completed(), c.Note).Scan(&c.UpdatedAt)
	if err != nil {
		return Checkin{}, fmt.Errorf("save check-in: %w", err)
	}
	return c, nil
}

// Between returns the user's check-ins from from to to inclusive, oldest first.
func (r *Repository) Between(ctx context.Context, userID uuid.UUID, from, to time.Time) ([]Checkin, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT user_id, plan_id, checkin_date, completed_habits, note, updated_at
		 FROM checkins WHERE user_id = $1 AND checkin_date BETWEEN $2 AND $3
		 ORDER BY checkin_date`, userID, from, to)
	if err != nil {
		return nil, fmt.Errorf("query check-ins: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Checkin, error) {
		var (
			c      Checkin
			habits []byte
		)
		if err := row.Scan(&c.UserID, &c.PlanID, &c.Date, &habits, &c.Note, &c.UpdatedAt); err != nil {
			return Checkin{}, fmt.Errorf("scan check-in: %w", err)
		}
		if err := json.Unmarshal(habits, &c.Habits); err != nil {
			return Checkin{}, fmt.Errorf("decode habits: %w", err)
		}
		return c, nil
	})
}

// ActiveDates returns, oldest first, the days up to to on which the user did
// at least one habit.
func (r *Repository) ActiveDates(ctx context.Context, userID uuid.UUID, to time.Time) ([]time.Time, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT checkin_date FROM checkins
		 WHERE user_id = $1 AND checkin_date <= $2 AND completed_count > 0
		 ORDER BY checkin_date`, userID, to)
	if err != nil {
		return nil, fmt.Errorf("query active days: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowTo[time.Time])
}
