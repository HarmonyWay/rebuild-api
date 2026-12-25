package plans

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	StatusQueued     = "queued"
	StatusGenerating = "generating"
	StatusReady      = "ready"
	StatusFailed     = "failed"
)

var (
	ErrNotFound = errors.New("plan not found")
	ErrBusy     = errors.New("plan generation already in progress")
)

// Plan is one generation request and, once ready, its result.
type Plan struct {
	ID                      uuid.UUID
	UserID                  uuid.UUID
	QuestionnaireResponseID uuid.UUID
	Status                  string
	Blueprint               Blueprint
	Content                 *PlanContent
	Model                   string
	PromptTokens            int
	CompletionTokens        int
	Attempts                int
	ErrorCode               string
	CreatedAt               time.Time
}

// Usage is what one successful generation cost.
type Usage struct {
	Model            string
	PromptTokens     int
	CompletionTokens int
}

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

const planColumns = `id, user_id, questionnaire_response_id, status, blueprint, content,
	COALESCE(llm_model, ''), COALESCE(prompt_tokens, 0), COALESCE(completion_tokens, 0),
	attempts, COALESCE(error_code, ''), created_at`

// Create queues a plan. It fails with ErrBusy if the user already has one
// queued or generating: the partial unique index decides, so two requests
// at once cannot both get through.
func (r *Repository) Create(ctx context.Context, userID, responseID uuid.UUID, bp Blueprint) (Plan, error) {
	data, err := json.Marshal(bp)
	if err != nil {
		return Plan{}, fmt.Errorf("encode blueprint: %w", err)
	}
	p, err := scanPlan(r.pool.QueryRow(ctx,
		`INSERT INTO plans (user_id, questionnaire_response_id, status, blueprint)
		 VALUES ($1, $2, 'queued', $3) RETURNING `+planColumns,
		userID, responseID, data))
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.ConstraintName == "plans_one_active_per_user" {
		return Plan{}, ErrBusy
	}
	return p, err
}

// Latest returns the user's most recent plan in any status.
func (r *Repository) Latest(ctx context.Context, userID uuid.UUID) (Plan, error) {
	return scanPlan(r.pool.QueryRow(ctx,
		`SELECT `+planColumns+` FROM plans WHERE user_id = $1
		 ORDER BY created_at DESC LIMIT 1`, userID))
}

// CountSince counts the user's plans created after since, except failed ones:
// a failure is our problem and should not use up the user's limit.
func (r *Repository) CountSince(ctx context.Context, userID uuid.UUID, since time.Time) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx,
		`SELECT count(*) FROM plans
		 WHERE user_id = $1 AND created_at > $2 AND status <> 'failed'`, userID, since).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count plans: %w", err)
	}
	return n, nil
}

// Claim takes the oldest queued plan for generation. SKIP LOCKED lets several
// workers claim at once without waiting for or taking the same plan.
// ok is false when the queue is empty.
func (r *Repository) Claim(ctx context.Context) (p Plan, ok bool, err error) {
	p, err = scanPlan(r.pool.QueryRow(ctx,
		`UPDATE plans SET status = 'generating', started_at = now(), attempts = attempts + 1
		 WHERE id = (
		     SELECT id FROM plans WHERE status = 'queued'
		     ORDER BY created_at FOR UPDATE SKIP LOCKED LIMIT 1
		 )
		 RETURNING `+planColumns))
	if errors.Is(err, ErrNotFound) {
		return Plan{}, false, nil
	}
	if err != nil {
		return Plan{}, false, err
	}
	return p, true, nil
}

// Complete stores a generated plan. Only a plan still generating is changed,
// so a plan already given up on is never overwritten.
func (r *Repository) Complete(ctx context.Context, id uuid.UUID, content PlanContent, usage Usage) error {
	data, err := json.Marshal(content)
	if err != nil {
		return fmt.Errorf("encode plan content: %w", err)
	}
	return r.finish(ctx, id,
		`UPDATE plans SET status = 'ready', content = $2, llm_model = $3,
		     prompt_tokens = $4, completion_tokens = $5, finished_at = now()
		 WHERE id = $1 AND status = 'generating'`,
		data, usage.Model, usage.PromptTokens, usage.CompletionTokens)
}

// Fail marks a generating plan as failed. code is shown to the user; detail is not.
func (r *Repository) Fail(ctx context.Context, id uuid.UUID, code, detail string) error {
	return r.finish(ctx, id,
		`UPDATE plans SET status = 'failed', error_code = $2, error = $3, finished_at = now()
		 WHERE id = $1 AND status = 'generating'`, code, detail)
}

// Requeue puts a plan interrupted by shutdown back in the queue. The attempt
// is given back: stopping the server is not the plan's fault.
func (r *Repository) Requeue(ctx context.Context, id uuid.UUID) error {
	return r.finish(ctx, id,
		`UPDATE plans SET status = 'queued', started_at = NULL, attempts = attempts - 1
		 WHERE id = $1 AND status = 'generating'`)
}

// RecoverStale handles plans left generating by a crashed server: they go back
// to the queue, or fail once they have used maxAttempts.
func (r *Repository) RecoverStale(ctx context.Context, olderThan time.Time, maxAttempts int, code string) (requeued, failed int64, err error) {
	tag, err := r.pool.Exec(ctx,
		`UPDATE plans SET status = 'failed', error_code = $3, error = 'stale: worker stopped responding', finished_at = now()
		 WHERE status = 'generating' AND started_at < $1 AND attempts >= $2`, olderThan, maxAttempts, code)
	if err != nil {
		return 0, 0, fmt.Errorf("fail stale plans: %w", err)
	}
	failed = tag.RowsAffected()
	tag, err = r.pool.Exec(ctx,
		`UPDATE plans SET status = 'queued', started_at = NULL
		 WHERE status = 'generating' AND started_at < $1`, olderThan)
	if err != nil {
		return 0, failed, fmt.Errorf("requeue stale plans: %w", err)
	}
	return tag.RowsAffected(), failed, nil
}

func (r *Repository) finish(ctx context.Context, id uuid.UUID, sql string, args ...any) error {
	tag, err := r.pool.Exec(ctx, sql, append([]any{id}, args...)...)
	if err != nil {
		return fmt.Errorf("update plan: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func scanPlan(row pgx.Row) (Plan, error) {
	var (
		p                  Plan
		blueprint, content []byte
	)
	err := row.Scan(&p.ID, &p.UserID, &p.QuestionnaireResponseID, &p.Status, &blueprint, &content,
		&p.Model, &p.PromptTokens, &p.CompletionTokens, &p.Attempts, &p.ErrorCode, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Plan{}, ErrNotFound
	}
	if err != nil {
		return Plan{}, fmt.Errorf("query plan: %w", err)
	}
	if err := json.Unmarshal(blueprint, &p.Blueprint); err != nil {
		return Plan{}, fmt.Errorf("decode blueprint: %w", err)
	}
	if content != nil {
		p.Content = new(PlanContent)
		if err := json.Unmarshal(content, p.Content); err != nil {
			return Plan{}, fmt.Errorf("decode plan content: %w", err)
		}
	}
	return p, nil
}
