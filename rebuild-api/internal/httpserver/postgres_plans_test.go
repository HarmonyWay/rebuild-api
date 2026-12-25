package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/HarmonyWay/rebuild-api/internal/auth"
	"github.com/HarmonyWay/rebuild-api/internal/jobs"
	"github.com/HarmonyWay/rebuild-api/internal/llm"
	"github.com/HarmonyWay/rebuild-api/internal/plans"
	"github.com/HarmonyWay/rebuild-api/internal/plans/planstest"
	"github.com/HarmonyWay/rebuild-api/internal/questionnaire"
	"github.com/HarmonyWay/rebuild-api/internal/questionnaire/qtest"
	"github.com/HarmonyWay/rebuild-api/internal/sessions"
	"github.com/HarmonyWay/rebuild-api/internal/users"
)

// fakeProvider plays the LLM: it reads the blueprint from the prompt and
// answers with a valid plan for it.
type fakeProvider struct{}

func (fakeProvider) CreateChatCompletion(_ context.Context, req llm.ChatRequest) (llm.ChatResponse, error) {
	var prompt struct {
		Blueprint plans.Blueprint `json:"blueprint"`
	}
	if err := json.Unmarshal([]byte(req.Messages[len(req.Messages)-1].Content), &prompt); err != nil {
		return llm.ChatResponse{}, err
	}
	data, err := json.Marshal(planstest.Content(prompt.Blueprint))
	if err != nil {
		return llm.ChatResponse{}, err
	}
	return llm.ChatResponse{
		Choices: []llm.Choice{{Message: llm.Message{Role: "assistant", Content: string(data)}}},
		Usage:   llm.Usage{PromptTokens: 100, CompletionTokens: 200},
	}, nil
}

func testUser(t *testing.T, pool *pgxpool.Pool) uuid.UUID {
	t.Helper()
	ctx := context.Background()
	u, err := users.NewRepository(pool).Create(ctx, "it-"+uuid.NewString()[:8]+"@example.com", "hash", "UTC")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, u.ID) })
	return u.ID
}

func TestPostgresPlanGeneration(t *testing.T) {
	pool := testDB(t)
	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	authService, err := auth.NewService(users.NewRepository(pool), sessions.NewRepository(pool), auth.NewTokens(testSecret))
	if err != nil {
		t.Fatal(err)
	}
	planRepo, answers := plans.NewRepository(pool), questionnaire.NewRepository(pool)
	gen := llm.NewPlanGenerator(fakeProvider{}, log, "fake-model", 0.4, 8000, 0)
	workers := jobs.NewPlanWorkers(planRepo, gen, log, 2)
	workerCtx, stop := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() { defer close(done); workers.Run(workerCtx) }()
	defer func() { stop(); <-done }()

	h := NewHandler(Deps{
		Log: log, Auth: authService, Questionnaire: answers,
		Plans:  plans.NewService(planRepo, answers, 3, workers.Wake),
		PingDB: pool.Ping, WebAppURL: "http://localhost:5173",
	})

	email := "it-" + uuid.NewString()[:8] + "@example.com"
	t.Cleanup(func() { pool.Exec(ctx, `DELETE FROM users WHERE email = $1`, email) })
	rec := do(h, "POST", "/auth/register", `{"email":"`+email+`","password":"correct-password"}`)
	wantStatus(t, rec, http.StatusCreated)
	cookie := rec.Result().Cookies()[0]

	wantStatus(t, do(h, "PUT", "/questionnaire", qtest.JSON, cookie), http.StatusOK)
	wantStatus(t, do(h, "POST", "/plans/generate", "", cookie), http.StatusAccepted)

	var body string
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		rec = do(h, "GET", "/plans/current", "", cookie)
		wantStatus(t, rec, http.StatusOK)
		if body = rec.Body.String(); strings.Contains(body, `"status":"ready"`) {
			break
		}
	}
	if !strings.Contains(body, `"status":"ready"`) || !strings.Contains(body, "Бесплатный совет") || strings.Contains(body, "Платная") {
		t.Fatalf("plan not ready or leaks paid content: %s", body)
	}

	var model string
	var tokens int
	err = pool.QueryRow(ctx, `SELECT llm_model, completion_tokens FROM plans p JOIN users u ON u.id = p.user_id
		WHERE u.email = $1`, email).Scan(&model, &tokens)
	if err != nil || model != "fake-model" || tokens != 200 {
		t.Fatalf("usage not stored: %q %d %v", model, tokens, err)
	}
}

func TestPostgresPlanRepository(t *testing.T) {
	pool := testDB(t)
	ctx := context.Background()
	repo, answers := plans.NewRepository(pool), questionnaire.NewRepository(pool)
	user := testUser(t, pool)
	resp, err := answers.Save(ctx, user, qtest.Valid())
	if err != nil {
		t.Fatal(err)
	}
	if got, err := answers.Latest(ctx, user); err != nil || got.ID != resp.ID || got.Answers.FaceShape != "oval" {
		t.Fatalf("Latest() = %+v, %v", got, err)
	}
	bp := plans.BuildBlueprint(qtest.Valid())

	p, err := repo.Create(ctx, user, resp.ID, bp)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Create(ctx, user, resp.ID, bp); !errors.Is(err, plans.ErrBusy) {
		t.Fatalf("second active plan: err = %v, want ErrBusy", err)
	}

	// Concurrent workers never claim the same plan.
	var (
		mu      sync.Mutex
		claimed int
		lease   plans.Lease
		wg      sync.WaitGroup
	)
	for range 5 {
		wg.Go(func() {
			if got, ok, err := repo.Claim(ctx); err == nil && ok && got.ID == p.ID {
				mu.Lock()
				claimed++
				lease = got.Lease()
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	if claimed != 1 {
		t.Fatalf("plan claimed %d times, want 1", claimed)
	}

	// Shutdown gives the attempt back; a stale plan is recovered, then fails.
	if err := repo.Requeue(ctx, lease); err != nil {
		t.Fatal(err)
	}
	for attempt := 1; attempt <= 2; attempt++ {
		if got, ok, err := repo.Claim(ctx); err != nil || !ok || got.Attempts != attempt {
			t.Fatalf("claim %d: attempts %d, ok %v, err %v", attempt, got.Attempts, ok, err)
		}
		requeued, failed, err := repo.RecoverStale(ctx, time.Now().Add(time.Second), 2, "generation_failed")
		if err != nil {
			t.Fatal(err)
		}
		if attempt == 1 && (requeued != 1 || failed != 0) || attempt == 2 && (requeued != 0 || failed != 1) {
			t.Fatalf("attempt %d: requeued %d, failed %d", attempt, requeued, failed)
		}
	}
	got, err := repo.Latest(ctx, user)
	if err != nil || got.Status != plans.StatusFailed || got.ErrorCode != "generation_failed" {
		t.Fatalf("Latest() = %+v, %v", got, err)
	}
	// A failed plan is final, and it does not count towards the limit.
	if err := repo.Complete(ctx, lease, planstest.Content(bp), plans.Usage{}); !errors.Is(err, plans.ErrNotFound) {
		t.Fatalf("Complete(failed) = %v, want ErrNotFound", err)
	}
	if n, err := repo.CountSince(ctx, user, time.Now().Add(-time.Hour)); err != nil || n != 0 {
		t.Fatalf("CountSince() = %d, %v; want 0", n, err)
	}

	// The next plan succeeds and counts.
	p2, err := repo.Create(ctx, user, resp.ID, bp)
	if err != nil {
		t.Fatal(err)
	}
	c2, _, _ := repo.Claim(ctx)
	if err := repo.Complete(ctx, c2.Lease(), planstest.Content(bp), plans.Usage{Model: "m", PromptTokens: 1, CompletionTokens: 2}); err != nil {
		t.Fatal(err)
	}
	got, err = repo.Latest(ctx, user)
	if err != nil || got.ID != p2.ID || got.Status != plans.StatusReady || got.Content == nil || got.Blueprint.Haircut.Directions[0] != bp.Haircut.Directions[0] {
		t.Fatalf("Latest() = %+v, %v", got, err)
	}
	if n, _ := repo.CountSince(ctx, user, time.Now().Add(-time.Hour)); n != 1 {
		t.Fatalf("CountSince() = %d, want 1", n)
	}
}

// A worker whose claim was taken away by stale recovery cannot change the
// plan once another worker has claimed it again.
func TestPostgresPlanLease(t *testing.T) {
	pool := testDB(t)
	ctx := context.Background()
	repo := plans.NewRepository(pool)
	user := testUser(t, pool)
	resp, err := questionnaire.NewRepository(pool).Save(ctx, user, qtest.Valid())
	if err != nil {
		t.Fatal(err)
	}
	bp := plans.BuildBlueprint(qtest.Valid())
	p, err := repo.Create(ctx, user, resp.ID, bp)
	if err != nil {
		t.Fatal(err)
	}

	first, ok, err := repo.Claim(ctx)
	if err != nil || !ok || first.ID != p.ID || first.LeaseID == uuid.Nil {
		t.Fatalf("claim 1: %+v, %v, %v", first, ok, err)
	}
	// The first worker stalls; the sweeper gives the plan to the queue again.
	if requeued, _, err := repo.RecoverStale(ctx, time.Now().Add(time.Second), 5, "generation_failed"); err != nil || requeued != 1 {
		t.Fatalf("RecoverStale() = %d, %v", requeued, err)
	}
	// While queued, the old lease is already dead.
	if err := repo.Requeue(ctx, first.Lease()); !errors.Is(err, plans.ErrNotFound) {
		t.Fatalf("Requeue(old lease, queued) = %v, want ErrNotFound", err)
	}
	second, ok, err := repo.Claim(ctx)
	if err != nil || !ok || second.ID != p.ID || second.Attempts != 2 || second.LeaseID == first.LeaseID {
		t.Fatalf("claim 2: %+v, %v, %v", second, ok, err)
	}

	// The first worker wakes up: none of its outcomes may touch attempt 2.
	if err := repo.Complete(ctx, first.Lease(), planstest.Content(bp), plans.Usage{Model: "stale"}); !errors.Is(err, plans.ErrNotFound) {
		t.Fatalf("Complete(old lease) = %v, want ErrNotFound", err)
	}
	if err := repo.Fail(ctx, first.Lease(), "generation_failed", "stale"); !errors.Is(err, plans.ErrNotFound) {
		t.Fatalf("Fail(old lease) = %v, want ErrNotFound", err)
	}
	if err := repo.Requeue(ctx, first.Lease()); !errors.Is(err, plans.ErrNotFound) {
		t.Fatalf("Requeue(old lease) = %v, want ErrNotFound", err)
	}
	got, err := repo.Latest(ctx, user)
	if err != nil || got.Status != plans.StatusGenerating || got.Attempts != 2 || got.LeaseID != second.LeaseID || got.Content != nil {
		t.Fatalf("attempt 2 was changed: %+v, %v", got, err)
	}

	// The current worker finishes normally, and then its lease is spent too.
	if err := repo.Complete(ctx, second.Lease(), planstest.Content(bp), plans.Usage{Model: "fresh"}); err != nil {
		t.Fatal(err)
	}
	if got, _ := repo.Latest(ctx, user); got.Status != plans.StatusReady || got.Model != "fresh" || got.LeaseID != uuid.Nil {
		t.Fatalf("after Complete: %+v", got)
	}
	if err := repo.Fail(ctx, second.Lease(), "generation_failed", ""); !errors.Is(err, plans.ErrNotFound) {
		t.Fatalf("Fail(after Complete) = %v, want ErrNotFound", err)
	}
}

// limitFixture gives a user with limit-1 ready plans today: one slot left.
func limitFixture(t *testing.T, pool *pgxpool.Pool, limit int) (user, responseID uuid.UUID, bp plans.Blueprint) {
	t.Helper()
	ctx := context.Background()
	user = testUser(t, pool)
	resp, err := questionnaire.NewRepository(pool).Save(ctx, user, qtest.Valid())
	if err != nil {
		t.Fatal(err)
	}
	bp = plans.BuildBlueprint(qtest.Valid())
	for range limit - 1 {
		insertReadyPlan(t, pool, user, resp.ID, bp)
	}
	return user, resp.ID, bp
}

type execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// insertReadyPlan writes a finished plan directly, as if generated.
func insertReadyPlan(t *testing.T, db execer, user, responseID uuid.UUID, bp plans.Blueprint) {
	t.Helper()
	bpJSON, _ := json.Marshal(bp)
	content, _ := json.Marshal(planstest.Content(bp))
	if _, err := db.Exec(context.Background(),
		`INSERT INTO plans (user_id, questionnaire_response_id, status, blueprint, content)
		 VALUES ($1, $2, 'ready', $3, $4)`, user, responseID, bpJSON, content); err != nil {
		t.Fatal(err)
	}
}

// The race from review: request A takes the last slot and its plan finishes
// before request B inserts. The one-active-plan index no longer stops B, so
// only the per-user lock keeps B from going over the limit.
func TestPostgresPlanLimitRace(t *testing.T) {
	pool := testDB(t)
	ctx := context.Background()
	repo := plans.NewRepository(pool)
	const limit = 3
	user, responseID, bp := limitFixture(t, pool, limit)

	// Request A, held between its check and its insert.
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT 1 FROM users WHERE id = $1 FOR UPDATE`, user); err != nil {
		t.Fatal(err)
	}

	// Request B arrives while A is in the middle.
	done := make(chan error, 1)
	go func() {
		_, err := repo.CreateWithinLimit(ctx, user, responseID, bp, time.Now().Add(-time.Hour), limit)
		done <- err
	}()
	select {
	case err := <-done:
		t.Fatalf("B did not wait for A: err = %v", err)
	case <-time.After(300 * time.Millisecond):
	}

	// A inserts the last plan, which is generated at once, and commits.
	insertReadyPlan(t, tx, user, responseID, bp)
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-done; !errors.Is(err, plans.ErrLimitReached) {
		t.Fatalf("B: err = %v, want ErrLimitReached", err)
	}
	if n, _ := repo.CountSince(ctx, user, time.Now().Add(-time.Hour)); n != limit {
		t.Fatalf("%d plans, want %d", n, limit)
	}
}

// Many requests for the last slot at once, each plan finished the moment it
// is created: exactly one gets through.
func TestPostgresPlanLimitConcurrent(t *testing.T) {
	pool := testDB(t)
	ctx := context.Background()
	repo := plans.NewRepository(pool)
	const limit = 3
	user, responseID, bp := limitFixture(t, pool, limit)

	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		created int
	)
	for range 20 {
		wg.Go(func() {
			p, err := repo.CreateWithinLimit(ctx, user, responseID, bp, time.Now().Add(-time.Hour), limit)
			switch {
			case err == nil:
				content, _ := json.Marshal(planstest.Content(bp))
				if _, err := pool.Exec(ctx, `UPDATE plans SET status = 'ready', content = $2 WHERE id = $1`, p.ID, content); err != nil {
					t.Error(err)
				}
				mu.Lock()
				created++
				mu.Unlock()
			case !errors.Is(err, plans.ErrBusy) && !errors.Is(err, plans.ErrLimitReached):
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if n, _ := repo.CountSince(ctx, user, time.Now().Add(-time.Hour)); created != 1 || n != limit {
		t.Fatalf("created %d, total %d; want 1 and %d", created, n, limit)
	}
}
