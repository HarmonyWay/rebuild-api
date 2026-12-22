package httpserver

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/HarmonyWay/rebuild-api.git/internal/plans"
)

type fakeService struct {
	user string
	err  error
}

func (s *fakeService) Enqueue(_ context.Context, user string) (PlanView, error) {
	s.user = user
	return PlanView{ID: "p1", Status: "queued"}, s.err
}
func (s *fakeService) Current(_ context.Context, user string) (PlanView, error) {
	s.user = user
	return PlanView{ID: "p1", Status: "ready"}, s.err
}

func TestRoutes(t *testing.T) {
	verified := func(*http.Request) (string, bool) { return "verified-user", true }
	denied := func(*http.Request) (string, bool) { return "", false }
	for _, tc := range []struct {
		name, method, path string
		identity           Identity
		err                error
		status             int
	}{
		{"health", "GET", "/api/v1/health", nil, nil, 200},
		{"unconfigured", "POST", "/api/v1/plans/generate", nil, nil, 503},
		{"unauthorized", "POST", "/api/v1/plans/generate", denied, nil, 401},
		{"queued", "POST", "/api/v1/plans/generate", verified, nil, 202},
		{"current", "GET", "/api/v1/plans/current", verified, nil, 200},
		{"missing", "GET", "/api/v1/plans/current", verified, ErrNotFound, 404},
		{"duplicate", "POST", "/api/v1/plans/generate", verified, ErrBusy, 409},
		{"failure", "POST", "/api/v1/plans/generate", verified, errors.New("secret provider detail"), 500},
		{"method", "GET", "/api/v1/plans/generate", verified, nil, 405},
	} {
		t.Run(tc.name, func(t *testing.T) {
			service := &fakeService{err: tc.err}
			req := httptest.NewRequest(tc.method, tc.path, nil)
			req.Header.Set("X-User-ID", "attacker")
			w := httptest.NewRecorder()
			New(service, tc.identity).ServeHTTP(w, req)
			if w.Code != tc.status {
				t.Fatalf("status %d: %s", w.Code, w.Body.String())
			}
			if service.user != "" && service.user != "verified-user" {
				t.Fatalf("unverified user: %s", service.user)
			}
			if (tc.status == 401 || tc.status == 503) && service.user != "" {
				t.Fatal("unauthorized service call")
			}
			if strings.Contains(w.Body.String(), "secret") {
				t.Fatal("internal error leaked")
			}
			if tc.status == 202 && w.Header().Get("Retry-After") != "2" {
				t.Fatal("missing polling hint")
			}
		})
	}
}

func TestFreePlanDoesNotExposePaidContent(t *testing.T) {
	pc := plans.PlanContent{Summary: "summary", Haircut: plans.Section{Teaser: "tip", Details: "paid-secret"}, Habits: []plans.Habit{{Description: "paid-secret"}}}
	w := httptest.NewRecorder()
	respond(w, 200, FreePlan(pc))
	if strings.Contains(w.Body.String(), "paid-secret") || strings.Contains(w.Body.String(), "details") || strings.Contains(w.Body.String(), "habits") {
		t.Fatal("paid content exposed")
	}
	if !strings.Contains(w.Body.String(), "tip") {
		t.Fatal("teaser missing")
	}
}
