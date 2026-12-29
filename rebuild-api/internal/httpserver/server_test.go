package httpserver

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/HarmonyWay/rebuild-api/internal/auth"
	"github.com/HarmonyWay/rebuild-api/internal/auth/authtest"
	"github.com/HarmonyWay/rebuild-api/internal/checkins"
	"github.com/HarmonyWay/rebuild-api/internal/checkins/checkinstest"
	"github.com/HarmonyWay/rebuild-api/internal/plans"
	"github.com/HarmonyWay/rebuild-api/internal/plans/planstest"
	"github.com/HarmonyWay/rebuild-api/internal/questionnaire/qtest"
)

const testSecret = "0123456789abcdef0123456789abcdef"

func newTestHandler(t *testing.T) (http.Handler, *authtest.Users) {
	t.Helper()
	return newTestHandlerWith(t, authtest.NewSessions())
}

func newTestHandlerWith(t *testing.T, sessionStore auth.SessionStore) (http.Handler, *authtest.Users) {
	t.Helper()
	env := newEnv(t, sessionStore)
	return env.h, env.users
}

// testEnv is a handler over in-memory stores.
type testEnv struct {
	h        http.Handler
	users    *authtest.Users
	plans    *planstest.Store
	answers  *qtest.Store
	checkins *checkinstest.Store
	deps     Deps
}

// withAdmins is the same handler, over the same stores, with these admins.
func (env testEnv) withAdmins(ids ...uuid.UUID) http.Handler {
	d := env.deps
	d.AdminUserIDs = ids
	return NewHandler(d)
}

func newEnv(t *testing.T, sessionStore auth.SessionStore) testEnv {
	t.Helper()
	env := testEnv{
		users: authtest.NewUsers(), plans: planstest.New(),
		answers: qtest.NewStore(), checkins: checkinstest.New(),
	}
	service, err := auth.NewService(env.users, sessionStore, auth.NewTokens(testSecret))
	if err != nil {
		t.Fatal(err)
	}
	env.deps = Deps{
		Log:           slog.New(slog.NewTextHandler(io.Discard, nil)),
		Auth:          service,
		Questionnaire: env.answers,
		Plans:         plans.NewService(env.plans, env.answers, 3, nil),
		Checkins:      checkins.NewService(env.checkins, env.plans, env.users),
		PingDB:        func(context.Context) error { return nil },
		WebAppURL:     "http://localhost:5173",
		SecureCookies: true,
	}
	env.h = NewHandler(env.deps)
	return env
}

func do(h http.Handler, method, path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func wantStatus(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, want, rec.Body)
	}
}

const validUser = `{"email":"user@example.com","password":"correct-password"}`

func TestAuthFlow(t *testing.T) {
	h, store := newTestHandler(t)

	rec := do(h, "POST", "/auth/register", validUser)
	wantStatus(t, rec, http.StatusCreated)
	if strings.Contains(rec.Body.String(), "password") {
		t.Fatalf("response exposes password data: %s", rec.Body)
	}

	// Email is matched regardless of case and surrounding spaces.
	rec = do(h, "POST", "/auth/login", `{"email":" User@Example.com ","password":"correct-password"}`)
	wantStatus(t, rec, http.StatusOK)
	cookie := rec.Result().Cookies()[0]
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || cookie.MaxAge != 30*24*3600 {
		t.Fatalf("unsafe cookie: %+v", cookie)
	}

	rec = do(h, "GET", "/me", "", cookie)
	wantStatus(t, rec, http.StatusOK)
	if !strings.Contains(rec.Body.String(), `"email":"user@example.com"`) {
		t.Fatalf("unexpected profile: %s", rec.Body)
	}

	// A second device gets its own session.
	other := do(h, "POST", "/auth/login", validUser).Result().Cookies()[0]

	rec = do(h, "POST", "/auth/logout", "", cookie)
	wantStatus(t, rec, http.StatusNoContent)
	if c := rec.Result().Cookies()[0]; c.MaxAge >= 0 || c.Value != "" {
		t.Fatalf("logout did not clear the cookie: %+v", c)
	}
	// The token is revoked on the server, not only removed from the browser.
	rec = do(h, "GET", "/me", "", cookie)
	wantStatus(t, rec, http.StatusUnauthorized)
	if c := rec.Result().Cookies(); len(c) != 1 || c[0].MaxAge >= 0 {
		t.Fatalf("a dead session cookie must be cleared: %+v", c)
	}
	wantStatus(t, do(h, "GET", "/me", "", other), http.StatusOK)

	// A live session of a deleted account must not work.
	store.Delete("user@example.com")
	wantStatus(t, do(h, "GET", "/me", "", other), http.StatusUnauthorized)
}

func TestMeRequiresValidToken(t *testing.T) {
	h, _ := newTestHandler(t)
	wantStatus(t, do(h, "GET", "/me", ""), http.StatusUnauthorized)
	wantStatus(t, do(h, "GET", "/me", "", &http.Cookie{Name: sessionCookie, Value: "forged"}), http.StatusUnauthorized)
}

func TestAuthErrors(t *testing.T) {
	tests := []struct {
		name, path, body string
		status           int
		code             string
	}{
		{"duplicate email", "/auth/register", `{"email":"USER@example.com","password":"another-password"}`, 409, "email_taken"},
		{"bad email", "/auth/register", `{"email":"nope","password":"correct-password"}`, 400, "invalid_email"},
		{"email with name", "/auth/register", `{"email":"Bob <bob@example.com>","password":"correct-password"}`, 400, "invalid_email"},
		{"short password", "/auth/register", `{"email":"a@example.com","password":"1234567"}`, 400, "invalid_password"},
		{"long password", "/auth/register", `{"email":"a@example.com","password":"` + strings.Repeat("a", 73) + `"}`, 400, "invalid_password"},
		{"broken json", "/auth/register", `{`, 400, "invalid_json"},
		// Same answer for both, so nobody can find out which emails are registered.
		{"wrong password", "/auth/login", `{"email":"user@example.com","password":"wrong-password"}`, 401, "invalid_credentials"},
		{"unknown email", "/auth/login", `{"email":"ghost@example.com","password":"correct-password"}`, 401, "invalid_credentials"},
	}
	h, _ := newTestHandler(t)
	wantStatus(t, do(h, "POST", "/auth/register", validUser), http.StatusCreated)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(h, "POST", tt.path, tt.body)
			wantStatus(t, rec, tt.status)
			if !strings.Contains(rec.Body.String(), `"`+tt.code+`"`) {
				t.Fatalf("body = %s, want code %s", rec.Body, tt.code)
			}
			if len(rec.Result().Cookies()) != 0 {
				t.Fatal("failed request must not set a cookie")
			}
		})
	}
}

func TestFormPostIsRejected(t *testing.T) {
	h, _ := newTestHandler(t)
	req := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(validUser))
	req.Header.Set("Content-Type", "text/plain")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	wantStatus(t, rec, http.StatusUnsupportedMediaType)
}

func TestAuthRateLimit(t *testing.T) {
	h, _ := newTestHandler(t)
	for range authBurst {
		wantStatus(t, do(h, "POST", "/auth/login", `{`), http.StatusBadRequest)
	}
	wantStatus(t, do(h, "POST", "/auth/login", `{`), http.StatusTooManyRequests)
}

func TestClientIP(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "10.0.0.1:1234"
	req.Header.Set("X-Forwarded-For", "1.1.1.1, 2.2.2.2")
	if got := clientIP(req, false); got != "10.0.0.1" {
		t.Errorf("without proxy: %s", got)
	}
	if got := clientIP(req, true); got != "2.2.2.2" {
		t.Errorf("behind proxy: %s", got)
	}
}

// failingSessions makes Delete fail while failDelete is set, as if the database were down.
type failingSessions struct {
	*authtest.Sessions
	failDelete bool
}

func (f *failingSessions) Delete(ctx context.Context, id uuid.UUID) error {
	if f.failDelete {
		return errors.New("database is down")
	}
	return f.Sessions.Delete(ctx, id)
}

func TestLogoutKeepsCookieWhenRevokeFails(t *testing.T) {
	store := &failingSessions{Sessions: authtest.NewSessions()}
	h, _ := newTestHandlerWith(t, store)
	cookie := do(h, "POST", "/auth/register", validUser).Result().Cookies()[0]

	store.failDelete = true
	rec := do(h, "POST", "/auth/logout", "", cookie)
	wantStatus(t, rec, http.StatusInternalServerError)
	if c := rec.Result().Cookies(); len(c) != 0 {
		t.Fatalf("failed logout must keep the cookie, got %+v", c)
	}
	wantStatus(t, do(h, "GET", "/me", "", cookie), http.StatusOK)

	// The browser still has the cookie, so the retry revokes the session.
	store.failDelete = false
	rec = do(h, "POST", "/auth/logout", "", cookie)
	wantStatus(t, rec, http.StatusNoContent)
	if c := rec.Result().Cookies(); len(c) != 1 || c[0].MaxAge >= 0 {
		t.Fatalf("logout did not clear the cookie: %+v", c)
	}
	wantStatus(t, do(h, "GET", "/me", "", cookie), http.StatusUnauthorized)
}

func TestReadJSONAcceptsExactlyOneValue(t *testing.T) {
	big := strings.Repeat(" ", maxBodyBytes) // whitespace is valid JSON padding
	tests := []struct {
		name, body string
		status     int
		code       string
	}{
		{"second object", validUser + `{"email":"x@example.com"}`, 400, "invalid_json"},
		{"trailing garbage", validUser + ` garbage`, 400, "invalid_json"},
		{"limit exceeded after a valid object", validUser + big, 413, "body_too_large"},
		{"limit exceeded inside the object", `{"email":"` + strings.Repeat("a", maxBodyBytes) + `"}`, 413, "body_too_large"},
		{"trailing whitespace", validUser + " \n", 401, "invalid_credentials"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, _ := newTestHandler(t) // fresh handler: the login rate limit is per handler
			rec := do(h, "POST", "/auth/login", tt.body)
			wantStatus(t, rec, tt.status)
			if !strings.Contains(rec.Body.String(), `"`+tt.code+`"`) {
				t.Fatalf("body = %s, want code %s", rec.Body, tt.code)
			}
		})
	}
}

func TestTimezone(t *testing.T) {
	h, store := newTestHandler(t)
	rec := do(h, "POST", "/auth/register", `{"email":"tz@example.com","password":"correct-password","timezone":"Asia/Almaty"}`)
	wantStatus(t, rec, http.StatusCreated)
	if !strings.Contains(rec.Body.String(), `"timezone":"Asia/Almaty"`) {
		t.Fatalf("body: %s", rec.Body)
	}
	cookie := rec.Result().Cookies()[0]

	// An unknown zone never blocks signup or login.
	rec = do(h, "POST", "/auth/register", `{"email":"bad@example.com","password":"correct-password","timezone":"Mars/Olympus"}`)
	wantStatus(t, rec, http.StatusCreated)
	if !strings.Contains(rec.Body.String(), `"timezone":"Europe/Moscow"`) {
		t.Fatalf("unknown zone must fall back to the default: %s", rec.Body)
	}
	wantStatus(t, do(h, "POST", "/auth/login", `{"email":"tz@example.com","password":"correct-password","timezone":"Local"}`), http.StatusOK)
	if u, _ := store.ByEmail(context.Background(), "tz@example.com"); u.Timezone != "Asia/Almaty" {
		t.Fatalf("invalid zone on login changed it to %q", u.Timezone)
	}

	// Logging in from another zone moves the user there.
	wantStatus(t, do(h, "POST", "/auth/login", `{"email":"tz@example.com","password":"correct-password","timezone":"Europe/Berlin"}`), http.StatusOK)
	if u, _ := store.ByEmail(context.Background(), "tz@example.com"); u.Timezone != "Europe/Berlin" {
		t.Fatalf("login did not update the zone: %q", u.Timezone)
	}

	wantStatus(t, do(h, "PATCH", "/me", `{"timezone":"Mars/Olympus"}`, cookie), http.StatusBadRequest)
	rec = do(h, "PATCH", "/me", `{"timezone":"Asia/Tokyo"}`, cookie)
	wantStatus(t, rec, http.StatusOK)
	if !strings.Contains(rec.Body.String(), `"timezone":"Asia/Tokyo"`) {
		t.Fatalf("body: %s", rec.Body)
	}
	wantStatus(t, do(h, "PATCH", "/me", `{"timezone":"Asia/Tokyo"}`), http.StatusUnauthorized)
}
