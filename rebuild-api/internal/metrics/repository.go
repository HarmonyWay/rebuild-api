package metrics

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// userRow is one user as the query returns it. Local dates are worked out in
// Go: zones are validated against Go's zone database, and Postgres may have an
// older one that does not know every zone we accept.
type userRow struct {
	CreatedAt time.Time
	Timezone  string
	Answered  bool
	HasPlan   bool
	// ActiveDates are dates with at least one habit done, oldest first.
	ActiveDates []time.Time
}

// excluded is true for users left out of the report ($1 emails, $2 domains).
const excluded = `(u.email = ANY($1::text[])
	OR EXISTS (SELECT 1 FROM unnest($2::text[]) AS d WHERE right(u.email, length(d)) = d))`

// Users returns the users registered at or after from and before to.
func (r *Repository) Users(ctx context.Context, ex Exclusions, from, to time.Time) ([]userRow, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT u.created_at, u.timezone,
		    EXISTS (SELECT 1 FROM questionnaire_responses q WHERE q.user_id = u.id),
		    EXISTS (SELECT 1 FROM plans p WHERE p.user_id = u.id AND p.status = 'ready'),
		    COALESCE((SELECT array_agg(c.checkin_date ORDER BY c.checkin_date)
		              FROM checkins c WHERE c.user_id = u.id AND c.completed_count > 0), '{}')
		FROM users u
		WHERE u.created_at >= $3 AND u.created_at < $4 AND NOT `+excluded, emptyIfNil(ex.Emails), emptyIfNil(ex.Domains), from, to)
	if err != nil {
		return nil, fmt.Errorf("query users: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[userRow])
}

// Generation reports plans created from from to to by users not excluded.
func (r *Repository) Generation(ctx context.Context, ex Exclusions, from, to time.Time) (Generation, error) {
	var g Generation
	err := r.pool.QueryRow(ctx, `
		SELECT count(*) FILTER (WHERE p.status = 'ready'),
		       count(*) FILTER (WHERE p.status = 'failed'),
		       count(*) FILTER (WHERE p.status IN ('queued', 'generating')),
		       percentile_cont(0.5) WITHIN GROUP (ORDER BY extract(epoch FROM p.finished_at - p.started_at))
		           FILTER (WHERE p.status = 'ready' AND p.started_at IS NOT NULL AND p.finished_at IS NOT NULL)
		FROM plans p JOIN users u ON u.id = p.user_id
		WHERE p.created_at >= $3 AND p.created_at < $4 AND NOT `+excluded,
		emptyIfNil(ex.Emails), emptyIfNil(ex.Domains), from, to,
	).Scan(&g.Ready, &g.Failed, &g.InProgress, &g.MedianSeconds)
	if err != nil {
		return Generation{}, fmt.Errorf("query generation: %w", err)
	}
	if g.MedianSeconds != nil {
		*g.MedianSeconds = float64(int(*g.MedianSeconds*10+0.5)) / 10
	}
	g.FailureRate = rate(g.Failed, g.Ready+g.Failed)
	return g, nil
}

// emptyIfNil keeps a nil slice from being sent as SQL NULL, which ANY treats
// as "unknown" rather than "no match".
func emptyIfNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
