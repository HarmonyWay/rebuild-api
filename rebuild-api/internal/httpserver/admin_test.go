package httpserver

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/HarmonyWay/rebuild-api/internal/auth/authtest"
)

func TestAdminMetricsAccess(t *testing.T) {
	env := newEnv(t, authtest.NewSessions())
	wantStatus(t, do(env.h, "GET", "/admin/metrics", ""), http.StatusUnauthorized)

	rec := do(env.h, "POST", "/auth/register", `{"email":"admin@example.com","password":"correct-password"}`)
	wantStatus(t, rec, http.StatusCreated)
	admin := rec.Result().Cookies()[0]
	var me struct{ ID uuid.UUID }
	if err := json.Unmarshal(rec.Body.Bytes(), &me); err != nil {
		t.Fatal(err)
	}
	user := loggedIn(t, env)
	h := env.withAdmins(me.ID)

	// Admins are matched by account id: a user is refused whatever the email.
	rec = do(h, "GET", "/admin/metrics", "", user)
	wantStatus(t, rec, http.StatusForbidden)
	if body := rec.Body.String(); body != `{"error":"forbidden"}`+"\n" {
		t.Fatalf("body: %q", body)
	}
	// Without the id in the list, even admin@example.com is a plain user.
	wantStatus(t, do(env.h, "GET", "/admin/metrics", "", admin), http.StatusForbidden)

	// Bad input is refused before any query runs.
	for path, code := range map[string]string{
		"/admin/metrics?from=yesterday":                "invalid_date",
		"/admin/metrics?from=2026-02-01&to=2026-01-01": "invalid_range",
		"/admin/metrics?from=2024-01-01&to=2026-01-01": "invalid_range",
	} {
		rec := do(h, "GET", path, "", admin)
		wantStatus(t, rec, http.StatusBadRequest)
		if body := rec.Body.String(); body != `{"error":"`+code+`"}`+"\n" {
			t.Errorf("%s: body %q, want %s", path, body, code)
		}
	}
}
