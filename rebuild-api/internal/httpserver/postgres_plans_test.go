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
	u, err := users.NewRepository(pool).Create(ctx, "it-"+uuid.NewString()[:8]+"@example.com", "hash")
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
		wg      sync.WaitGroup
	)
	for range 5 {
		wg.Go(func() {
			if got, ok, err := repo.Claim(ctx); err == nil && ok && got.ID == p.ID {
				mu.Lock()
				claimed++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	if claimed != 1 {
		t.Fatalf("plan claimed %d times, want 1", claimed)
	}

	// Shutdown gives the attempt back; a stale plan is recovered, then fails.
	if err := repo.Requeue(ctx, p.ID); err != nil {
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
	if err := repo.Complete(ctx, p.ID, planstest.Content(bp), plans.Usage{}); !errors.Is(err, plans.ErrNotFound) {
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
	repo.Claim(ctx)
	if err := repo.Complete(ctx, p2.ID, planstest.Content(bp), plans.Usage{Model: "m", PromptTokens: 1, CompletionTokens: 2}); err != nil {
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
