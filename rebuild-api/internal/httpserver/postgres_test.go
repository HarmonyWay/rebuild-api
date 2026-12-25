package httpserver

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/HarmonyWay/rebuild-api/internal/auth"
	"github.com/HarmonyWay/rebuild-api/internal/db"
	"github.com/HarmonyWay/rebuild-api/internal/sessions"
	"github.com/HarmonyWay/rebuild-api/internal/users"
	"github.com/HarmonyWay/rebuild-api/migrations"
)

const latestSchemaVersion = 8

// testDB connects to TEST_DATABASE_URL with an up-to-date schema. These tests
// drop all tables, so they refuse any database whose name does not end in _test.
func testDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set; run `make test-integration`")
	}
	u, err := url.Parse(dsn)
	if err != nil || !strings.HasSuffix(u.Path, "_test") {
		t.Fatalf("TEST_DATABASE_URL must be a URL of a database named *_test, got %q", dsn)
	}
	if _, err := db.Migrate(dsn); err != nil {
		t.Fatal(err)
	}
	pool, err := db.Connect(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestPostgresMigrations(t *testing.T) {
	testDB(t)
	dsn := os.Getenv("TEST_DATABASE_URL")

	// Every down migration must undo its up migration cleanly.
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		t.Fatal(err)
	}
	m, err := migrate.NewWithSourceInstance("iofs", src, strings.Replace(dsn, "postgres://", "pgx5://", 1))
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Down(); err != nil {
		t.Fatalf("down: %v", err)
	}
	m.Close()

	for range 2 { // the second run must be a no-op
		v, err := db.Migrate(dsn)
		if err != nil || v != latestSchemaVersion {
			t.Fatalf("Migrate() = %d, %v; want %d", v, err, latestSchemaVersion)
		}
	}
}

func TestPostgresAuthFlow(t *testing.T) {
	pool := testDB(t)
	ctx := context.Background()
	service, err := auth.NewService(users.NewRepository(pool), sessions.NewRepository(pool), auth.NewTokens(testSecret))
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(Deps{
		Log:       slog.New(slog.NewTextHandler(io.Discard, nil)),
		Auth:      service,
		PingDB:    pool.Ping,
		WebAppURL: "http://localhost:5173",
	})

	email := "it-" + uuid.NewString()[:8] + "@example.com"
	creds := `{"email":"` + email + `","password":"correct-password"}`
	t.Cleanup(func() { pool.Exec(ctx, `DELETE FROM users WHERE email = $1`, email) })

	wantStatus(t, do(h, "GET", "/health", ""), http.StatusOK)

	rec := do(h, "POST", "/auth/register", creds)
	wantStatus(t, rec, http.StatusCreated)
	phone := rec.Result().Cookies()[0]
	// The unique index sees the email in lower case.
	wantStatus(t, do(h, "POST", "/auth/register", strings.ToUpper(creds)), http.StatusConflict)

	rec = do(h, "POST", "/auth/login", creds)
	wantStatus(t, rec, http.StatusOK)
	laptop := rec.Result().Cookies()[0]

	wantStatus(t, do(h, "GET", "/me", "", phone), http.StatusOK)
	wantStatus(t, do(h, "POST", "/auth/logout", "", phone), http.StatusNoContent)
	wantStatus(t, do(h, "GET", "/me", "", phone), http.StatusUnauthorized)
	wantStatus(t, do(h, "GET", "/me", "", laptop), http.StatusOK)

	// updated_at follows any UPDATE.
	var created, updated time.Time
	err = pool.QueryRow(ctx,
		`UPDATE users SET password_hash = password_hash WHERE email = $1 RETURNING created_at, updated_at`,
		email).Scan(&created, &updated)
	if err != nil || !updated.After(created) {
		t.Fatalf("updated_at = %v, created_at = %v, err = %v; want updated_at to move", updated, created, err)
	}

	// Deleting the account deletes its sessions.
	if _, err := pool.Exec(ctx, `DELETE FROM users WHERE email = $1`, email); err != nil {
		t.Fatal(err)
	}
	wantStatus(t, do(h, "GET", "/me", "", laptop), http.StatusUnauthorized)
}

func TestPostgresSessions(t *testing.T) {
	pool := testDB(t)
	ctx := context.Background()
	repo := sessions.NewRepository(pool)

	user, err := users.NewRepository(pool).Create(ctx, "it-"+uuid.NewString()[:8]+"@example.com", "hash", "UTC")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, user.ID) })

	now := time.Now().Truncate(time.Microsecond) // Postgres keeps microseconds
	live, err := repo.Create(ctx, user.ID, now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	dead, err := repo.Create(ctx, user.ID, now.Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}

	if err := repo.Extend(ctx, live.ID, now.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	got, err := repo.ByID(ctx, live.ID)
	if err != nil || got.UserID != user.ID || !got.ExpiresAt.Equal(now.Add(2*time.Hour)) {
		t.Fatalf("ByID() = %+v, %v", got, err)
	}

	if err := repo.DeleteExpired(ctx, user.ID, now); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.ByID(ctx, dead.ID); !errors.Is(err, sessions.ErrNotFound) {
		t.Fatalf("expired session: err = %v, want ErrNotFound", err)
	}
	if _, err := repo.ByID(ctx, live.ID); err != nil {
		t.Fatalf("live session was deleted: %v", err)
	}

	if err := repo.Delete(ctx, live.ID); err != nil {
		t.Fatal(err)
	}
	if err := repo.Delete(ctx, live.ID); err != nil {
		t.Fatalf("second Delete() = %v, want nil", err)
	}
	if err := repo.Extend(ctx, live.ID, now); !errors.Is(err, sessions.ErrNotFound) {
		t.Fatalf("Extend(deleted) = %v, want ErrNotFound", err)
	}
}
