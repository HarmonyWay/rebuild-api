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

// Upsert saves the user's check-in for c.Date, replacing an earlier one that day.
func (r *Repository) Upsert(ctx context.Context, c Checkin) (Checkin, error) {
	habits, err := json.Marshal(c.Habits)
	if err != nil {
		return Checkin{}, fmt.Errorf("encode habits: %w", err)
	}
	err = r.pool.QueryRow(ctx,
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
// LastDate returns the date of the user's newest check-in; ErrNotFound if none.
func (r *Repository) LastDate(ctx context.Context, userID uuid.UUID) (time.Time, error) {
	var d *time.Time
	if err := r.pool.QueryRow(ctx, `SELECT max(checkin_date) FROM checkins WHERE user_id = $1`, userID).Scan(&d); err != nil {
		return time.Time{}, fmt.Errorf("query last check-in: %w", err)
	}
	if d == nil {
		return time.Time{}, ErrNotFound
	}
	return *d, nil
}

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
