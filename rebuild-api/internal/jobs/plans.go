// Package jobs runs background work inside the API process.
package jobs

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/HarmonyWay/rebuild-api/internal/llm"
	"github.com/HarmonyWay/rebuild-api/internal/plans"
)

// ErrorCodeGenerationFailed is shown to the user for any failed generation;
// the details stay in the plans.error column and the logs.
const ErrorCodeGenerationFailed = "generation_failed"

type PlanQueue interface {
	Claim(ctx context.Context) (plans.Plan, bool, error)
	Complete(ctx context.Context, lease plans.Lease, content plans.PlanContent, usage plans.Usage) error
	Fail(ctx context.Context, lease plans.Lease, code, detail string) error
	Requeue(ctx context.Context, lease plans.Lease) error
	RecoverStale(ctx context.Context, olderThan time.Time, maxAttempts int, code string) (requeued, failed int64, err error)
}

type PlanGenerator interface {
	GeneratePlan(ctx context.Context, in llm.GenerateInput) (llm.PlanResult, error)
}

// PlanWorkers generates queued plans with a fixed number of workers, so a
// burst of requests waits in Postgres instead of flooding the LLM provider.
type PlanWorkers struct {
	queue   PlanQueue
	gen     PlanGenerator
	log     *slog.Logger
	workers int
	wake    chan struct{}

	// Tunables; tests shorten them.
	PollInterval  time.Duration // how often idle workers look at the queue
	JobTimeout    time.Duration // longest one generation may take
	StaleAfter    time.Duration // a plan generating longer than this is abandoned
	SweepInterval time.Duration // how often abandoned plans are recovered
	MaxAttempts   int           // abandoned this many times, a plan fails
}

func NewPlanWorkers(queue PlanQueue, gen PlanGenerator, log *slog.Logger, workers int) *PlanWorkers {
	return &PlanWorkers{
		queue: queue, gen: gen, log: log, workers: workers,
		wake:          make(chan struct{}, 1),
		PollInterval:  5 * time.Second,
		JobTimeout:    3 * time.Minute,
		StaleAfter:    10 * time.Minute,
		SweepInterval: time.Minute,
		MaxAttempts:   3,
	}
}

// Wake makes an idle worker look at the queue now. It never blocks.
func (w *PlanWorkers) Wake() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

// Run works until ctx is canceled, then waits for every worker to stop.
// A plan interrupted by the shutdown goes back to the queue.
func (w *PlanWorkers) Run(ctx context.Context) {
	var wg sync.WaitGroup
	wg.Go(func() { w.sweep(ctx) })
	for range w.workers {
		wg.Go(func() { w.work(ctx) })
	}
	wg.Wait()
}

func (w *PlanWorkers) work(ctx context.Context) {
	ticker := time.NewTicker(w.PollInterval)
	defer ticker.Stop()
	for ctx.Err() == nil { // stopping: take no new plans
		plan, ok, err := w.queue.Claim(ctx)
		if err != nil && ctx.Err() == nil {
			w.log.ErrorContext(ctx, "claim plan failed", "error", err)
		}
		if ok {
			w.process(ctx, plan)
			continue // more may be waiting
		}
		select {
		case <-ctx.Done():
			return
		case <-w.wake:
		case <-ticker.C:
		}
	}
}

func (w *PlanWorkers) process(ctx context.Context, plan plans.Plan) {
	log := w.log.With("plan_id", plan.ID, "attempt", plan.Attempts)
	jobCtx, cancel := context.WithTimeout(ctx, w.JobTimeout)
	defer cancel()

	result, genErr := w.gen.GeneratePlan(jobCtx, llm.GenerateInput{Blueprint: plan.Blueprint})

	// The outcome is saved even when shutdown canceled ctx.
	saveCtx, cancelSave := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancelSave()
	var err error
	switch {
	case genErr == nil:
		err = w.queue.Complete(saveCtx, plan.Lease(), result.Content, plans.Usage{
			Model:            result.Model,
			PromptTokens:     result.Usage.PromptTokens,
			CompletionTokens: result.Usage.CompletionTokens,
		})
		if err == nil {
			log.InfoContext(ctx, "plan ready", "duration_ms", result.Duration.Milliseconds())
		}
	case ctx.Err() != nil: // shutting down, not the plan's fault
		err = w.queue.Requeue(saveCtx, plan.Lease())
		log.InfoContext(saveCtx, "plan requeued on shutdown")
	default:
		err = w.queue.Fail(saveCtx, plan.Lease(), ErrorCodeGenerationFailed, genErr.Error())
		log.WarnContext(ctx, "plan generation failed", "error", genErr)
	}
	if err != nil {
		// ErrNotFound: stale recovery took the plan away while this worker was
		// stuck, and it may belong to another worker now. Otherwise the plan
		// stays generating and the sweeper requeues it later.
		log.ErrorContext(saveCtx, "save plan outcome failed", "error", err)
	}
}

// sweep recovers plans abandoned by a crashed server, at start and periodically.
func (w *PlanWorkers) sweep(ctx context.Context) {
	ticker := time.NewTicker(w.SweepInterval)
	defer ticker.Stop()
	for {
		requeued, failed, err := w.queue.RecoverStale(ctx, time.Now().Add(-w.StaleAfter), w.MaxAttempts, ErrorCodeGenerationFailed)
		switch {
		case err != nil && !errors.Is(err, context.Canceled):
			w.log.ErrorContext(ctx, "recover stale plans failed", "error", err)
		case requeued > 0 || failed > 0:
			w.log.WarnContext(ctx, "recovered stale plans", "requeued", requeued, "failed", failed)
			w.Wake()
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
