package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const maxResponseBytes = 10 << 20

// OpenAICompatClient calls any OpenAI-compatible /chat/completions endpoint
// (Kimi/Moonshot, DeepSeek, OpenAI, OpenRouter) by changing base URL, key, and model.
type OpenAICompatClient struct {
	baseURL string
	apiKey  string
	model   string
	http    *http.Client
}

// NewOpenAICompatClient builds a client with a dedicated HTTP client bounded by timeout.
func NewOpenAICompatClient(baseURL, apiKey, model string, timeout time.Duration) *OpenAICompatClient {
	return &OpenAICompatClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  apiKey,
		model:   model,
		http:    &http.Client{Timeout: timeout},
	}
}

func (c *OpenAICompatClient) CreateChatCompletion(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	if req.Model == "" {
		req.Model = c.model
	}
	body, err := json.Marshal(req)
	if err != nil {
		return ChatResponse{}, fmt.Errorf("llm: encode request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return ChatResponse{}, fmt.Errorf("llm: build request: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return ChatResponse{}, fmt.Errorf("llm: request failed: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return ChatResponse{}, fmt.Errorf("llm: read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ChatResponse{}, mapHTTPError(resp, data, c.apiKey)
	}

	var out ChatResponse
	if err := json.Unmarshal(data, &out); err != nil {
		return ChatResponse{}, &ValidationError{Reasons: []string{"response body is not valid JSON"}}
	}
	if len(out.Choices) == 0 || strings.TrimSpace(out.Choices[0].Message.Content) == "" {
		return ChatResponse{}, &ValidationError{Reasons: []string{"response contains no message content"}}
	}
	if out.Choices[0].FinishReason == "length" {
		return ChatResponse{}, ErrTruncated
	}
	return out, nil
}

func mapHTTPError(resp *http.Response, body []byte, apiKey string) error {
	msg := sanitizeBody(body, apiKey)
	switch resp.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return &AuthError{StatusCode: resp.StatusCode, Message: msg}
	case http.StatusTooManyRequests:
		return &RateLimitError{RetryAfter: parseRetryAfter(resp.Header.Get("Retry-After")), Message: msg}
	}
	return &ProviderError{
		StatusCode: resp.StatusCode,
		Message:    msg,
		Retryable:  resp.StatusCode >= 500 || resp.StatusCode == http.StatusRequestTimeout,
	}
}

func parseRetryAfter(v string) time.Duration {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0
	}
	if secs, err := strconv.Atoi(v); err == nil && secs > 0 {
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil {
		if d := time.Until(t); d > 0 {
			return d
		}
	}
	return 0
}

func sanitizeBody(body []byte, apiKey string) string {
	const maxLen = 500
	s := strings.TrimSpace(string(body))
	if apiKey != "" {
		s = strings.ReplaceAll(s, apiKey, "[redacted]")
	}
	if len(s) > maxLen {
		s = s[:maxLen] + "..."
	}
	return s
}
