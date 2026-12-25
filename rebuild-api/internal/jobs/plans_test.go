package jobs

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/HarmonyWay/rebuild-api/internal/llm"
	"github.com/HarmonyWay/rebuild-api/internal/plans"
	"github.com/HarmonyWay/rebuild-api/internal/plans/planstest"
)

// fakeGenerator answers with fn; by default it returns a valid plan.
type fakeGenerator struct {
	fn func(ctx context.Context, in llm.GenerateInput) (llm.PlanResult, error)
}

func (f fakeGenerator) GeneratePlan(ctx context.Context, in llm.GenerateInput) (llm.PlanResult, error) {
	if f.fn != nil {
		return f.fn(ctx, in)
	}
	return llm.PlanResult{Content: planstest.Content(in.Blueprint), Model: "fake",
		Usage: llm.Usage{PromptTokens: 10, CompletionTokens: 20}}, nil
}

func startWorkers(t *testing.T, store *planstest.Store, gen PlanGenerator) (*PlanWorkers, context.CancelFunc, chan struct{}) {
	t.Helper()
	w := NewPlanWorkers(store, gen, slog.New(slog.NewTextHandler(io.Discard, nil)), 2)
	w.PollInterval = time.Hour // only Wake may start work, so the test proves it does
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); w.Run(ctx) }()
	t.Cleanup(func() { cancel(); <-done })
	return w, cancel, done
}

func queue(t *testing.T, store *planstest.Store) plans.Plan {
	t.Helper()
	p, err := store.Create(context.Background(), uuid.New(), uuid.New(),
		plans.Blueprint{HabitKeys: []string{"a", "b", "c"}})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func waitStatus(t *testing.T, store *planstest.Store, id uuid.UUID, want string) plans.Plan {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if p := store.Get(id); p.Status == want {
			return p
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("plan status = %q, want %q", store.Get(id).Status, want)
	return plans.Plan{}
}

func TestWorkerGeneratesPlan(t *testing.T) {
	store := planstest.New()
	w, _, _ := startWorkers(t, store, fakeGenerator{})
	p := queue(t, store)
	w.Wake()
	got := waitStatus(t, store, p.ID, plans.StatusReady)
	if got.Content == nil || got.Model != "fake" || got.CompletionTokens != 20 {
		t.Fatalf("result not saved: %+v", got)
	}
}

func TestWorkerFailsPlan(t *testing.T) {
	store := planstest.New()
	w, _, _ := startWorkers(t, store, fakeGenerator{fn: func(context.Context, llm.GenerateInput) (llm.PlanResult, error) {
		return llm.PlanResult{}, &llm.ValidationError{Reasons: []string{"bad json"}}
	}})
	p := queue(t, store)
	w.Wake()
	if got := waitStatus(t, store, p.ID, plans.StatusFailed); got.ErrorCode != ErrorCodeGenerationFailed {
		t.Fatalf("error code = %q", got.ErrorCode)
	}
}

func TestShutdownRequeuesPlan(t *testing.T) {
	store := planstest.New()
	started := make(chan struct{})
	w, cancel, done := startWorkers(t, store, fakeGenerator{fn: func(ctx context.Context, _ llm.GenerateInput) (llm.PlanResult, error) {
		close(started)
		<-ctx.Done() // a long LLM call, interrupted by shutdown
		return llm.PlanResult{}, ctx.Err()
	}})
	p := queue(t, store)
	w.Wake()
	<-started
	cancel()
	<-done
	got := store.Get(p.ID)
	if got.Status != plans.StatusQueued || got.Attempts != 0 {
		t.Fatalf("after shutdown: status %q, attempts %d; want queued, 0", got.Status, got.Attempts)
	}
}

func TestJobTimeoutFailsPlan(t *testing.T) {
	store := planstest.New()
	w := NewPlanWorkers(store, fakeGenerator{fn: func(ctx context.Context, _ llm.GenerateInput) (llm.PlanResult, error) {
		<-ctx.Done()
		return llm.PlanResult{}, ctx.Err()
	}}, slog.New(slog.NewTextHandler(io.Discard, nil)), 1)
	w.JobTimeout = 20 * time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); w.Run(ctx) }()
	defer func() { cancel(); <-done }()

	p := queue(t, store)
	w.Wake()
	// The timeout is the plan's failure, not a shutdown: it must not be requeued.
	waitStatus(t, store, p.ID, plans.StatusFailed)
}
