package httpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/HarmonyWay/rebuild-api/internal/auth/authtest"
	"github.com/HarmonyWay/rebuild-api/internal/plans"
	"github.com/HarmonyWay/rebuild-api/internal/plans/planstest"
)

func TestCheckinEndpoints(t *testing.T) {
	env := newEnv(t, authtest.NewSessions())
	wantStatus(t, do(env.h, "GET", "/checkins", ""), http.StatusUnauthorized)
	cookie := loggedIn(t, env)
	body := `{"completed":["skincare_am"],"note":"утро ок"}`

	rec := do(env.h, "PUT", "/checkins/today", body, cookie)
	wantStatus(t, rec, http.StatusConflict)
	if !strings.Contains(rec.Body.String(), "plan_required") {
		t.Fatalf("body: %s", rec.Body)
	}

	// Generate and finish a plan.
	wantStatus(t, do(env.h, "PUT", "/questionnaire", qtestJSON, cookie), http.StatusOK)
	wantStatus(t, do(env.h, "POST", "/plans/generate", "", cookie), http.StatusAccepted)
	ctx := context.Background()
	p, _, _ := env.plans.Claim(ctx)
	env.plans.Complete(ctx, p.Lease(), planstest.Content(p.Blueprint), plans.Usage{})

	for _, tc := range []struct{ body, code string }{
		{`{"completed":["fly"]}`, "unknown_habit"},
		{`{"completed":["skincare_am","skincare_am"]}`, "duplicate_habit"},
		{`{"note":"` + strings.Repeat("a", 501) + `"}`, "note_too_long"},
	} {
		rec := do(env.h, "PUT", "/checkins/today", tc.body, cookie)
		wantStatus(t, rec, http.StatusBadRequest)
		if !strings.Contains(rec.Body.String(), tc.code) {
			t.Errorf("want %s, body: %s", tc.code, rec.Body)
		}
	}

	rec = do(env.h, "PUT", "/checkins/today", body, cookie)
	wantStatus(t, rec, http.StatusOK)
	if b := rec.Body.String(); !strings.Contains(b, `"completed":["skincare_am"]`) || !strings.Contains(b, "утро ок") {
		t.Fatalf("body: %s", b)
	}

	rec = do(env.h, "GET", "/checkins", "", cookie)
	wantStatus(t, rec, http.StatusOK)
	var o overviewView
	if err := json.Unmarshal(rec.Body.Bytes(), &o); err != nil {
		t.Fatal(err)
	}
	if len(o.Habits) != 3 || o.Today == nil || o.Streak.Current != 1 || len(o.History) != 30 {
		t.Fatalf("unexpected overview: %s", rec.Body)
	}
	// The user registered without a zone, so days are Moscow days.
	if last := o.History[29]; last.Date != o.Date || o.Today.Date != o.Date || last.Completed != 1 || last.Total != 3 {
		t.Fatalf("today in history: %+v, overview date %s", last, o.Date)
	}
}
