package llm

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand"
	"strings"
	"time"

	"github.com/HarmonyWay/rebuild-api.git/internal/plans"
)

// GenerateInput is everything PlanGenerator needs for one plan generation.
type GenerateInput struct {
	Blueprint       plans.Blueprint
	AllowedImageIDs []string
}

// PlanResult is a successfully generated and validated plan plus observability data.
type PlanResult struct {
	Content  plans.PlanContent
	Usage    Usage
	Model    string
	Attempts int
	Duration time.Duration
}

// PlanGenerator orchestrates prompt building, provider calls, validation, and retries.
// Business code (jobs worker, plans service) depends on this level only.
type PlanGenerator struct {
	client          ChatClient
	logger          *slog.Logger
	model           string
	temperature     float64
	maxOutputTokens int
	maxRetries      int
	retryBaseDelay  time.Duration

	sleep     func(ctx context.Context, d time.Duration) error
	randFloat func() float64
}

// NewPlanGenerator builds a generator. logger may be nil (falls back to slog.Default).
func NewPlanGenerator(client ChatClient, logger *slog.Logger, model string, temperature float64, maxOutputTokens, maxRetries int) *PlanGenerator {
	if logger == nil {
		logger = slog.Default()
	}
	return &PlanGenerator{
		client:          client,
		logger:          logger,
		model:           model,
		temperature:     temperature,
		maxOutputTokens: maxOutputTokens,
		maxRetries:      maxRetries,
		retryBaseDelay:  2 * time.Second,
		sleep:           sleepWithContext,
		randFloat:       rand.Float64,
	}
}

// GeneratePlan produces a validated PlanContent, retrying retryable failures up to maxRetries times.
func (g *PlanGenerator) GeneratePlan(ctx context.Context, in GenerateInput) (PlanResult, error) {
	start := time.Now()
	messages, err := BuildPlanMessages(in.Blueprint, in.AllowedImageIDs)
	if err != nil {
		return PlanResult{}, err
	}
	req := ChatRequest{
		Model:          g.model,
		Messages:       messages,
		Temperature:    g.temperature,
		MaxTokens:      g.maxOutputTokens,
		ResponseFormat: &ResponseFormat{Type: "json_object"},
	}

	maxAttempts := g.maxRetries + 1
	attempts := 0
	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		attempts = attempt
		attemptStart := time.Now()
		resp, callErr := g.client.CreateChatCompletion(ctx, req)
		if callErr == nil {
			if len(resp.Choices) == 0 || strings.TrimSpace(resp.Choices[0].Message.Content) == "" {
				callErr = &ValidationError{Reasons: []string{"provider returned no message content"}}
			} else if content, valErr := ParseAndValidatePlan(resp.Choices[0].Message.Content, in.Blueprint, in.AllowedImageIDs); valErr == nil {
				g.logger.InfoContext(ctx, "llm plan generated",
					slog.String("model", g.model),
					slog.Int("attempt", attempt),
					slog.Int64("duration_ms", time.Since(attemptStart).Milliseconds()),
					slog.Int("prompt_tokens", resp.Usage.PromptTokens),
					slog.Int("completion_tokens", resp.Usage.CompletionTokens),
				)
				return PlanResult{
					Content:  content,
					Usage:    resp.Usage,
					Model:    g.model,
					Attempts: attempts,
					Duration: time.Since(start),
				}, nil
			} else {
				callErr = valErr
			}
		}
		lastErr = callErr
		g.logger.WarnContext(ctx, "llm plan generation attempt failed",
			slog.String("model", g.model),
			slog.Int("attempt", attempt),
			slog.Int64("duration_ms", time.Since(attemptStart).Milliseconds()),
			slog.String("error", callErr.Error()),
		)

		if attempt == maxAttempts || !isRetryable(callErr) {
			break
		}
		if ctx.Err() != nil {
			return PlanResult{}, ctx.Err()
		}
		if sleepErr := g.sleep(ctx, g.backoff(attempt, callErr)); sleepErr != nil {
			return PlanResult{}, sleepErr
		}
	}
	return PlanResult{}, fmt.Errorf("llm: generate plan failed after %d attempt(s): %w", attempts, lastErr)
}

func (g *PlanGenerator) backoff(attempt int, err error) time.Duration {
	base := g.retryBaseDelay << (attempt - 1)
	var rateLimitErr *RateLimitError
	if errors.As(err, &rateLimitErr) && rateLimitErr.RetryAfter > base {
		base = rateLimitErr.RetryAfter
	}
	jitter := 0.5 + g.randFloat()
	return time.Duration(float64(base) * jitter)
}

func sleepWithContext(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
