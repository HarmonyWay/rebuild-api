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
	"github.com/HarmonyWay/rebuild-api/internal/questionnaire"
	"github.com/HarmonyWay/rebuild-api/internal/questionnaire/qtest"
)

const qtestJSON = qtest.JSON

// loggedIn registers a user and returns its session cookie.
func loggedIn(t *testing.T, env testEnv) *http.Cookie {
	t.Helper()
	rec := do(env.h, "POST", "/auth/register", validUser)
	wantStatus(t, rec, http.StatusCreated)
	return rec.Result().Cookies()[0]
}

func TestQuestionnaireSchemaIsPublic(t *testing.T) {
	env := newEnv(t, authtest.NewSessions())
	rec := do(env.h, "GET", "/questionnaire/schema", "")
	wantStatus(t, rec, http.StatusOK)
	var body schemaResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Version != questionnaire.SchemaVersion || len(body.Questions) != len(questionnaire.Schema) {
		t.Fatalf("unexpected schema: version %d, %d questions", body.Version, len(body.Questions))
	}
}

func TestQuestionnaireAnswers(t *testing.T) {
	env := newEnv(t, authtest.NewSessions())
	wantStatus(t, do(env.h, "GET", "/questionnaire", ""), http.StatusUnauthorized)
	cookie := loggedIn(t, env)

	wantStatus(t, do(env.h, "GET", "/questionnaire", "", cookie), http.StatusNotFound)

	rec := do(env.h, "PUT", "/questionnaire", `{"gender":"robot"}`, cookie)
	wantStatus(t, rec, http.StatusBadRequest)
	if b := rec.Body.String(); !strings.Contains(b, `"invalid_answers"`) || !strings.Contains(b, `"gender":"invalid_option"`) ||
		!strings.Contains(b, `"face_shape":"required"`) {
		t.Fatalf("validation errors not reported per field: %s", b)
	}

	rec = do(env.h, "PUT", "/questionnaire", qtestJSON, cookie)
	wantStatus(t, rec, http.StatusOK)
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Error("personal data must not be cached")
	}
	rec = do(env.h, "GET", "/questionnaire", "", cookie)
	wantStatus(t, rec, http.StatusOK)
	if b := rec.Body.String(); !strings.Contains(b, `"face_shape":"oval"`) || !strings.Contains(b, `"outdated":false`) {
		t.Fatalf("unexpected answers: %s", b)
	}
}

func TestPlanEndpoints(t *testing.T) {
	env := newEnv(t, authtest.NewSessions())
	wantStatus(t, do(env.h, "POST", "/plans/generate", ""), http.StatusUnauthorized)
	cookie := loggedIn(t, env)

	wantStatus(t, do(env.h, "GET", "/plans/current", "", cookie), http.StatusNotFound)
	rec := do(env.h, "POST", "/plans/generate", "", cookie)
	wantStatus(t, rec, http.StatusConflict)
	if !strings.Contains(rec.Body.String(), "questionnaire_required") {
		t.Fatalf("body: %s", rec.Body)
	}

	wantStatus(t, do(env.h, "PUT", "/questionnaire", qtestJSON, cookie), http.StatusOK)
	rec = do(env.h, "POST", "/plans/generate", "", cookie)
	wantStatus(t, rec, http.StatusAccepted)
	if rec.Header().Get("Retry-After") == "" || !strings.Contains(rec.Body.String(), `"status":"queued"`) {
		t.Fatalf("headers %v, body %s", rec.Header(), rec.Body)
	}
	rec = do(env.h, "POST", "/plans/generate", "", cookie)
	wantStatus(t, rec, http.StatusConflict)
	if !strings.Contains(rec.Body.String(), "generation_in_progress") {
		t.Fatalf("body: %s", rec.Body)
	}

	// A worker finishes the plan.
	ctx := context.Background()
	p, _, _ := env.plans.Claim(ctx)
	if err := env.plans.Complete(ctx, p.Lease(), planstest.Content(p.Blueprint), plans.Usage{}); err != nil {
		t.Fatal(err)
	}
	rec = do(env.h, "GET", "/plans/current", "", cookie)
	wantStatus(t, rec, http.StatusOK)
	body := rec.Body.String()
	if !strings.Contains(body, `"status":"ready"`) || !strings.Contains(body, "Бесплатный совет") || !strings.Contains(body, `"habit"`) {
		t.Fatalf("free content missing: %s", body)
	}
	if strings.Contains(body, "Платная") || strings.Contains(body, "details") {
		t.Fatalf("paid content leaked: %s", body)
	}
	if rec.Header().Get("Retry-After") != "" {
		t.Error("a ready plan needs no polling")
	}
}

func TestPlanLimit(t *testing.T) {
	env := newEnv(t, authtest.NewSessions())
	cookie := loggedIn(t, env)
	wantStatus(t, do(env.h, "PUT", "/questionnaire", qtestJSON, cookie), http.StatusOK)
	ctx := context.Background()
	for range 3 {
		wantStatus(t, do(env.h, "POST", "/plans/generate", "", cookie), http.StatusAccepted)
		p, _, _ := env.plans.Claim(ctx)
		env.plans.Complete(ctx, p.Lease(), planstest.Content(p.Blueprint), plans.Usage{})
	}
	rec := do(env.h, "POST", "/plans/generate", "", cookie)
	wantStatus(t, rec, http.StatusTooManyRequests)
	if !strings.Contains(rec.Body.String(), "generation_limit_reached") {
		t.Fatalf("body: %s", rec.Body)
	}
}
