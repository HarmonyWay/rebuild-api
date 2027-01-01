package httpserver

import (
	"net/http"
	"strings"
	"testing"
)

func TestDisabledGenerationDoesNotEnqueue(t *testing.T) {
	// No plan service is attached: touching the queue would panic.
	s := &server{generationDisabled: true}
	rec := do(http.HandlerFunc(s.generatePlan), "POST", "/plans/generate", "{}")
	wantStatus(t, rec, http.StatusServiceUnavailable)
	if !strings.Contains(rec.Body.String(), `"generation_unavailable"`) {
		t.Fatalf("unexpected response: %s", rec.Body)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("generation response must not be cached")
	}
}
