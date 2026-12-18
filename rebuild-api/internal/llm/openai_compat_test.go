package llm

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type capturedRequest struct {
	Model          string          `json:"model"`
	Messages       []Message       `json:"messages"`
	ResponseFormat *ResponseFormat `json:"response_format"`
}

func newTestClient(t *testing.T, handler http.HandlerFunc) *OpenAICompatClient {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return NewOpenAICompatClient(srv.URL, "test-key", "test-model", 50*time.Millisecond)
}

const successBody = `{
	"choices": [{"message": {"role": "assistant", "content": "{\"summary\":\"ok\"}"}, "finish_reason": "stop"}],
	"usage": {"prompt_tokens": 10, "completion_tokens": 5}
}`

func TestCreateChatCompletionSuccess(t *testing.T) {
	var got capturedRequest
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if auth := r.Header.Get("Authorization"); auth != "Bearer test-key" {
			t.Errorf("unexpected Authorization header: %q", auth)
		}
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(successBody))
	})

	resp, err := client.CreateChatCompletion(context.Background(), ChatRequest{
		Messages:       []Message{{Role: "user", Content: "hi"}},
		Temperature:    0.4,
		MaxTokens:      100,
		ResponseFormat: &ResponseFormat{Type: "json_object"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Model != "test-model" {
		t.Errorf("expected default model test-model, got %q", got.Model)
	}
	if got.ResponseFormat == nil || got.ResponseFormat.Type != "json_object" {
		t.Errorf("expected response_format json_object, got %+v", got.ResponseFormat)
	}
	if resp.Choices[0].Message.Content != `{"summary":"ok"}` {
		t.Errorf("unexpected content: %q", resp.Choices[0].Message.Content)
	}
	if resp.Usage.PromptTokens != 10 || resp.Usage.CompletionTokens != 5 {
		t.Errorf("unexpected usage: %+v", resp.Usage)
	}
}

func TestCreateChatCompletionUnauthorized(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error": {"message": "invalid key test-key"}}`))
	})

	_, err := client.CreateChatCompletion(context.Background(), ChatRequest{})
	var authErr *AuthError
	if !errors.As(err, &authErr) {
		t.Fatalf("expected AuthError, got %T: %v", err, err)
	}
	if strings.Contains(err.Error(), "test-key") {
		t.Errorf("API key leaked into error message: %v", err)
	}
	if isRetryable(err) {
		t.Error("AuthError must not be retryable")
	}
}

func TestCreateChatCompletionRateLimited(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "3")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"error": "slow down"}`))
	})

	_, err := client.CreateChatCompletion(context.Background(), ChatRequest{})
	var rateErr *RateLimitError
	if !errors.As(err, &rateErr) {
		t.Fatalf("expected RateLimitError, got %T: %v", err, err)
	}
	if rateErr.RetryAfter != 3*time.Second {
		t.Errorf("expected RetryAfter 3s, got %s", rateErr.RetryAfter)
	}
	if !isRetryable(err) {
		t.Error("RateLimitError must be retryable")
	}
}

func TestCreateChatCompletionServerErrorRetryable(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error": "boom"}`))
	})

	_, err := client.CreateChatCompletion(context.Background(), ChatRequest{})
	var providerErr *ProviderError
	if !errors.As(err, &providerErr) {
		t.Fatalf("expected ProviderError, got %T: %v", err, err)
	}
	if !providerErr.Retryable {
		t.Error("500 must be retryable")
	}
}

func TestCreateChatCompletionBadRequestNotRetryable(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error": "bad request"}`))
	})

	_, err := client.CreateChatCompletion(context.Background(), ChatRequest{})
	var providerErr *ProviderError
	if !errors.As(err, &providerErr) {
		t.Fatalf("expected ProviderError, got %T: %v", err, err)
	}
	if providerErr.Retryable {
		t.Error("400 must not be retryable")
	}
}

func TestCreateChatCompletionTruncated(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices": [{"message": {"role": "assistant", "content": "{\"summary\":\"ok\""}, "finish_reason": "length"}],
			"usage": {"prompt_tokens": 10, "completion_tokens": 4000}
		}`))
	})

	_, err := client.CreateChatCompletion(context.Background(), ChatRequest{})
	if !errors.Is(err, ErrTruncated) {
		t.Fatalf("expected ErrTruncated, got %v", err)
	}
	if !isRetryable(err) {
		t.Error("ErrTruncated must be retryable")
	}
}

func TestCreateChatCompletionEmptyChoices(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices": [], "usage": {"prompt_tokens": 1, "completion_tokens": 0}}`))
	})

	_, err := client.CreateChatCompletion(context.Background(), ChatRequest{})
	var valErr *ValidationError
	if !errors.As(err, &valErr) {
		t.Fatalf("expected ValidationError, got %T: %v", err, err)
	}
}

func TestCreateChatCompletionTimeout(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
		_, _ = w.Write([]byte(successBody))
	})

	_, err := client.CreateChatCompletion(context.Background(), ChatRequest{})
	if err == nil {
		t.Fatal("expected timeout error")
	}
	if !strings.Contains(err.Error(), "deadline") && !strings.Contains(err.Error(), "timeout") {
		t.Errorf("expected deadline/timeout error, got: %v", err)
	}
}

func TestSanitizeBodyRedactsKey(t *testing.T) {
	got := sanitizeBody([]byte(`{"error": "key test-key is invalid"}`), "test-key")
	if strings.Contains(got, "test-key") {
		t.Errorf("key not redacted: %s", got)
	}
	const long = "abcdefghijklmnopqrstuvwxyz0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789abcdefghijklmnopqrstuvwxyz0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789abcdefghijklmnopqrstuvwxyz0123456789"
	got = sanitizeBody([]byte(long), "")
	if len(got) > 503 {
		t.Errorf("body not truncated: %d chars", len(got))
	}
}
