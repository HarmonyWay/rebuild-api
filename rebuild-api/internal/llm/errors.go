package llm

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// AuthError indicates invalid or missing API credentials. Not retryable.
type AuthError struct {
	StatusCode int
	Message    string
}

func (e *AuthError) Error() string {
	return fmt.Sprintf("llm: authentication failed (status %d), check LLM_API_KEY: %s", e.StatusCode, e.Message)
}

// RateLimitError indicates the provider throttled the request. Retryable.
type RateLimitError struct {
	RetryAfter time.Duration
	Message    string
}

func (e *RateLimitError) Error() string {
	if e.RetryAfter > 0 {
		return fmt.Sprintf("llm: rate limited, retry after %s: %s", e.RetryAfter, e.Message)
	}
	return fmt.Sprintf("llm: rate limited: %s", e.Message)
}

// ProviderError is a non-2xx provider response.
type ProviderError struct {
	StatusCode int
	Message    string
	Retryable  bool
}

func (e *ProviderError) Error() string {
	return fmt.Sprintf("llm: provider error (status %d): %s", e.StatusCode, e.Message)
}

// ValidationError indicates the model output failed JSON, schema, or safety validation.
type ValidationError struct {
	Reasons []string
}

func (e *ValidationError) Error() string {
	return "llm: invalid plan output: " + strings.Join(e.Reasons, "; ")
}

// ErrTruncated indicates the provider stopped at max_tokens before finishing the JSON document.
var ErrTruncated = errors.New("llm: response truncated by max_tokens")

// isRetryable reports whether a failed attempt is worth retrying.
func isRetryable(err error) bool {
	if err == nil {
		return false
	}
	var authErr *AuthError
	if errors.As(err, &authErr) {
		return false
	}
	var providerErr *ProviderError
	if errors.As(err, &providerErr) {
		return providerErr.Retryable
	}
	if errors.Is(err, context.Canceled) {
		return false
	}
	return true
}
