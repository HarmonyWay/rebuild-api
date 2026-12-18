package llm

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/HarmonyWay/rebuild-api.git/internal/plans"
)

type fakeChatClient struct {
	calls int
	last  ChatRequest
	next  func(call int) (ChatResponse, error)
}

func (f *fakeChatClient) CreateChatCompletion(_ context.Context, req ChatRequest) (ChatResponse, error) {
	f.calls++
	f.last = req
	return f.next(f.calls)
}

func okResponse(content string) ChatResponse {
	return ChatResponse{
		Choices: []Choice{{Message: Message{Role: "assistant", Content: content}, FinishReason: "stop"}},
		Usage:   Usage{PromptTokens: 100, CompletionTokens: 200},
	}
}

func newTestGenerator(client ChatClient) *PlanGenerator {
	g := NewPlanGenerator(client, nil, "test-model", 0.4, 4000, 1)
	g.sleep = func(context.Context, time.Duration) error { return nil }
	g.randFloat = func() float64 { return 0.5 }
	return g
}

func testGenerateInput() GenerateInput {
	return GenerateInput{
		Blueprint: plans.Blueprint{
			Haircut:  plans.HaircutBlueprint{Directions: []string{"кроп"}},
			HabitKeys: []string{"skincare_am", "skincare_pm", "haircare"},
		},
		AllowedImageIDs: testImageIDs,
	}
}

func TestGeneratePlanSuccessFirstAttempt(t *testing.T) {
	fake := &fakeChatClient{next: func(int) (ChatResponse, error) {
		return okResponse(validPlanJSON), nil
	}}
	gen := newTestGenerator(fake)

	res, err := gen.GeneratePlan(context.Background(), testGenerateInput())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Attempts != 1 || fake.calls != 1 {
		t.Errorf("expected 1 attempt, got attempts=%d calls=%d", res.Attempts, fake.calls)
	}
	if res.Model != "test-model" {
		t.Errorf("unexpected model: %q", res.Model)
	}
	if res.Usage.PromptTokens != 100 || res.Usage.CompletionTokens != 200 {
		t.Errorf("unexpected usage: %+v", res.Usage)
	}
	if res.Content.Summary == "" || len(res.Content.Habits) != 3 {
		t.Errorf("unexpected content: %+v", res.Content)
	}
	if fake.last.ResponseFormat == nil || fake.last.ResponseFormat.Type != "json_object" {
		t.Errorf("expected json_object response format, got %+v", fake.last.ResponseFormat)
	}
}

func TestGeneratePlanRetriesOnInvalidJSON(t *testing.T) {
	fake := &fakeChatClient{next: func(call int) (ChatResponse, error) {
		if call == 1 {
			return okResponse("not json at all"), nil
		}
		return okResponse(validPlanJSON), nil
	}}
	gen := newTestGenerator(fake)

	res, err := gen.GeneratePlan(context.Background(), testGenerateInput())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Attempts != 2 || fake.calls != 2 {
		t.Errorf("expected 2 attempts, got attempts=%d calls=%d", res.Attempts, fake.calls)
	}
}

func TestGeneratePlanNoRetryOnAuthError(t *testing.T) {
	fake := &fakeChatClient{next: func(int) (ChatResponse, error) {
		return ChatResponse{}, &AuthError{StatusCode: 401, Message: "bad key"}
	}}
	gen := newTestGenerator(fake)

	_, err := gen.GeneratePlan(context.Background(), testGenerateInput())
	if err == nil {
		t.Fatal("expected error")
	}
	var authErr *AuthError
	if !errors.As(err, &authErr) {
		t.Errorf("expected wrapped AuthError, got %T", err)
	}
	if fake.calls != 1 {
		t.Errorf("AuthError must not be retried, got %d calls", fake.calls)
	}
}

func TestGeneratePlanRetriesOnRateLimit(t *testing.T) {
	fake := &fakeChatClient{next: func(call int) (ChatResponse, error) {
		if call == 1 {
			return ChatResponse{}, &RateLimitError{RetryAfter: time.Second, Message: "slow down"}
		}
		return okResponse(validPlanJSON), nil
	}}
	gen := newTestGenerator(fake)

	res, err := gen.GeneratePlan(context.Background(), testGenerateInput())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Attempts != 2 {
		t.Errorf("expected 2 attempts, got %d", res.Attempts)
	}
}

func TestGeneratePlanExhaustsRetries(t *testing.T) {
	fake := &fakeChatClient{next: func(int) (ChatResponse, error) {
		return ChatResponse{}, &ProviderError{StatusCode: 500, Message: "boom", Retryable: true}
	}}
	gen := newTestGenerator(fake)

	_, err := gen.GeneratePlan(context.Background(), testGenerateInput())
	if err == nil {
		t.Fatal("expected error")
	}
	if fake.calls != 2 {
		t.Errorf("expected 2 calls (1 retry), got %d", fake.calls)
	}
	if !strings.Contains(err.Error(), "after 2 attempt(s)") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestGeneratePlanContextCanceledDuringBackoff(t *testing.T) {
	fake := &fakeChatClient{next: func(int) (ChatResponse, error) {
		return ChatResponse{}, &RateLimitError{Message: "slow down"}
	}}
	gen := newTestGenerator(fake)
	gen.sleep = func(context.Context, time.Duration) error { return context.Canceled }

	_, err := gen.GeneratePlan(context.Background(), testGenerateInput())
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if fake.calls != 1 {
		t.Errorf("expected 1 call before canceled backoff, got %d", fake.calls)
	}
}

func TestGeneratePlanZeroRetries(t *testing.T) {
	fake := &fakeChatClient{next: func(int) (ChatResponse, error) {
		return ChatResponse{}, &ProviderError{StatusCode: 500, Message: "boom", Retryable: true}
	}}
	gen := NewPlanGenerator(fake, nil, "test-model", 0.4, 4000, 0)
	gen.sleep = func(context.Context, time.Duration) error { return nil }

	_, err := gen.GeneratePlan(context.Background(), testGenerateInput())
	if err == nil {
		t.Fatal("expected error")
	}
	if fake.calls != 1 {
		t.Errorf("expected exactly 1 call with zero retries, got %d", fake.calls)
	}
}

func TestBackoffHonorsRetryAfter(t *testing.T) {
	fake := &fakeChatClient{next: func(int) (ChatResponse, error) { return ChatResponse{}, nil }}
	gen := newTestGenerator(fake)

	plain := gen.backoff(1, &ProviderError{StatusCode: 500, Retryable: true})
	rateLimited := gen.backoff(1, &RateLimitError{RetryAfter: 30 * time.Second})
	if rateLimited < 30*time.Second {
		t.Errorf("backoff must honor Retry-After >= 30s, got %s", rateLimited)
	}
	if plain >= rateLimited {
		t.Errorf("plain backoff %s should be smaller than rate-limit backoff %s", plain, rateLimited)
	}
}

func TestGeneratePlanEmptyChoicesNoPanic(t *testing.T) {
	fake := &fakeChatClient{next: func(int) (ChatResponse, error) {
		return ChatResponse{}, nil
	}}
	gen := newTestGenerator(fake)

	_, err := gen.GeneratePlan(context.Background(), testGenerateInput())
	if err == nil {
		t.Fatal("expected error for empty choices")
	}
	if !strings.Contains(err.Error(), "no message content") {
		t.Errorf("unexpected error: %v", err)
	}
	if fake.calls != 2 {
		t.Errorf("empty choices must be retried, got %d calls", fake.calls)
	}
}

func TestGeneratePlanLogsValidationReasons(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))

	fake := &fakeChatClient{next: func(int) (ChatResponse, error) {
		return okResponse("definitely not json"), nil
	}}
	gen := NewPlanGenerator(fake, logger, "test-model", 0.4, 4000, 0)
	gen.sleep = func(context.Context, time.Duration) error { return nil }

	_, err := gen.GeneratePlan(context.Background(), testGenerateInput())
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(buf.String(), "not valid plan JSON") {
		t.Errorf("warn log must contain validation reasons, got: %s", buf.String())
	}
}
