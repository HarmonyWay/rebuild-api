package questionnaire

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

var ErrNotFound = errors.New("questionnaire not answered")

// Response is one stored submission.
type Response struct {
	ID            uuid.UUID
	UserID        uuid.UUID
	SchemaVersion int
	Answers       Answers
	CreatedAt     time.Time
}

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// Save stores validated answers as the user's current submission.
func (r *Repository) Save(ctx context.Context, userID uuid.UUID, a Answers) (Response, error) {
	data, err := json.Marshal(a)
	if err != nil {
		return Response{}, fmt.Errorf("encode answers: %w", err)
	}
	resp := Response{UserID: userID, SchemaVersion: SchemaVersion, Answers: a}
	err = r.pool.QueryRow(ctx,
		`INSERT INTO questionnaire_responses (user_id, schema_version, answers)
		 VALUES ($1, $2, $3) RETURNING id, created_at`,
		userID, SchemaVersion, data).Scan(&resp.ID, &resp.CreatedAt)
	if err != nil {
		return Response{}, fmt.Errorf("save answers: %w", err)
	}
	return resp, nil
}

// Latest returns the user's most recent submission.
func (r *Repository) Latest(ctx context.Context, userID uuid.UUID) (Response, error) {
	var (
		resp Response
		data []byte
	)
	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, schema_version, answers, created_at
		 FROM questionnaire_responses WHERE user_id = $1
		 ORDER BY created_at DESC LIMIT 1`, userID).
		Scan(&resp.ID, &resp.UserID, &resp.SchemaVersion, &data, &resp.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Response{}, ErrNotFound
	}
	if err != nil {
		return Response{}, fmt.Errorf("query answers: %w", err)
	}
	if err := json.Unmarshal(data, &resp.Answers); err != nil {
		return Response{}, fmt.Errorf("decode answers: %w", err)
	}
	return resp, nil
}
