package httpserver

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/HarmonyWay/rebuild-api/internal/checkins"
	"github.com/HarmonyWay/rebuild-api/internal/plans"
	"github.com/HarmonyWay/rebuild-api/internal/plans/planstest"
	"github.com/HarmonyWay/rebuild-api/internal/questionnaire"
	"github.com/HarmonyWay/rebuild-api/internal/questionnaire/qtest"
	"github.com/HarmonyWay/rebuild-api/internal/users"
)

func TestPostgresCheckins(t *testing.T) {
	pool := testDB(t)
	ctx := context.Background()
	user := testUser(t, pool)

	// A ready plan to check in against, then a newer one still queued.
	resp, err := questionnaire.NewRepository(pool).Save(ctx, user, qtest.Valid())
	if err != nil {
		t.Fatal(err)
	}
	planRepo := plans.NewRepository(pool)
	bp := plans.BuildBlueprint(qtest.Valid())
	p, err := planRepo.Create(ctx, user, resp.ID, bp)
	if err != nil {
		t.Fatal(err)
	}
	claimed, _, _ := planRepo.Claim(ctx)
	if err := planRepo.Complete(ctx, claimed.Lease(), planstest.Content(bp), plans.Usage{}); err != nil {
		t.Fatal(err)
	}
	if _, err := planRepo.Create(ctx, user, resp.ID, bp); err != nil {
		t.Fatal(err)
	}
	if got, err := planRepo.LatestReady(ctx, user); err != nil || got.ID != p.ID {
		t.Fatalf("LatestReady() = %v, %v; want the ready plan", got.ID, err)
	}

	repo := checkins.NewRepository(pool)
	service := checkins.NewService(repo, planRepo, users.NewRepository(pool)) // testUser lives in UTC
	today := time.Now().UTC().Format("2006-01-02")
	habit := bp.HabitKeys[0]

	if _, err := service.CheckIn(ctx, user, checkins.Input{Completed: []string{habit}, Note: "первый"}); err != nil {
		t.Fatal(err)
	}
	c, err := service.CheckIn(ctx, user, checkins.Input{Completed: nil, Note: "передумал"})
	if err != nil || c.Completed() != 0 {
		t.Fatalf("upsert: %+v, %v", c, err)
	}

	// History written directly: 2 and 1 days ago done, today empty.
	todayDate, _ := checkins.ParseDate(today)
	for _, n := range []int{2, 1} {
		if _, err := repo.Upsert(ctx, checkins.Checkin{UserID: user, PlanID: p.ID, Date: todayDate.AddDate(0, 0, -n),
			Habits: map[string]bool{habit: true}}); err != nil {
			t.Fatal(err)
		}
	}
	o, err := service.Overview(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	if o.Today == nil || o.Today.Note != "передумал" || o.Today.Completed() != 0 {
		t.Fatalf("today: %+v", o.Today)
	}
	if o.Current != 2 || o.Longest != 2 {
		t.Fatalf("streaks = %d, %d; want 2, 2 (today still open)", o.Current, o.Longest)
	}
	if got := o.History[len(o.History)-3]; !got.Date.Equal(todayDate.AddDate(0, 0, -2)) || got.Completed != 1 || got.Total != 1 {
		t.Fatalf("history: %+v", got)
	}
	if last, err := repo.LastDate(ctx, user); err != nil || !last.Equal(todayDate) {
		t.Fatalf("LastDate() = %v, %v; want today", last, err)
	}
	if _, err := repo.LastDate(ctx, uuid.New()); !errors.Is(err, checkins.ErrNotFound) {
		t.Fatalf("LastDate(no check-ins) = %v, want ErrNotFound", err)
	}
	var rows int
	pool.QueryRow(ctx, `SELECT count(*) FROM checkins WHERE user_id = $1`, user).Scan(&rows)
	if rows != 3 {
		t.Fatalf("%d rows, want 3: one per day", rows)
	}
}

func TestPostgresUserTimezone(t *testing.T) {
	pool := testDB(t)
	ctx := context.Background()
	repo := users.NewRepository(pool)

	// Accounts created before the column existed get the default zone.
	var id uuid.UUID
	email := "it-" + uuid.NewString()[:8] + "@example.com"
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, password_hash) VALUES ($1, 'hash') RETURNING id`, email).Scan(&id); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, id) })
	if u, err := repo.ByID(ctx, id); err != nil || u.Timezone != users.DefaultTimezone {
		t.Fatalf("default zone: %q, %v", u.Timezone, err)
	}

	if err := repo.SetTimezone(ctx, id, "Asia/Almaty"); err != nil {
		t.Fatal(err)
	}
	if u, err := repo.ByEmail(ctx, email); err != nil || u.Timezone != "Asia/Almaty" {
		t.Fatalf("after SetTimezone: %q, %v", u.Timezone, err)
	}
	if err := repo.SetTimezone(ctx, uuid.New(), "Asia/Almaty"); !errors.Is(err, users.ErrNotFound) {
		t.Fatalf("unknown user: %v", err)
	}
}
