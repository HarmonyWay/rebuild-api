package httpserver

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/HarmonyWay/rebuild-api/internal/metrics"
)

func TestPostgresMetrics(t *testing.T) {
	pool := testDB(t)
	ctx := context.Background()
	run := uuid.NewString()[:8]
	at := func(s string) time.Time {
		v, err := time.Parse(time.RFC3339, s)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	user := func(name, zone, created string) uuid.UUID {
		t.Helper()
		var id uuid.UUID
		email := name + "-" + run + "@metrics.test"
		switch name {
		case "team":
			email = "team-" + run + "@team.example"
		case "qa":
			email = "qa@qa-" + run + ".test"
		}
		if err := pool.QueryRow(ctx,
			`INSERT INTO users (email, password_hash, timezone, created_at) VALUES ($1, 'hash', $2, $3) RETURNING id`,
			email, zone, at(created)).Scan(&id); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, id) })
		return id
	}
	answer := func(u uuid.UUID) uuid.UUID {
		t.Helper()
		var id uuid.UUID
		if err := pool.QueryRow(ctx,
			`INSERT INTO questionnaire_responses (user_id, schema_version, answers) VALUES ($1, 1, '{}') RETURNING id`,
			u).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	plan := func(u, resp uuid.UUID, status, started, finished string) uuid.UUID {
		t.Helper()
		var id uuid.UUID
		content := any(nil)
		if status == "ready" {
			content = "{}"
		}
		if err := pool.QueryRow(ctx,
			`INSERT INTO plans (user_id, questionnaire_response_id, status, blueprint, content, created_at, started_at, finished_at)
			 VALUES ($1, $2, $3, '{}', $4::jsonb, $5, $5, $6) RETURNING id`,
			u, resp, status, content, at(started), at(finished)).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	checkin := func(u, p uuid.UUID, day string, done int) {
		t.Helper()
		if _, err := pool.Exec(ctx,
			`INSERT INTO checkins (user_id, plan_id, checkin_date, completed_habits, completed_count)
			 VALUES ($1, $2, $3, '{}', $4)`, u, p, day, done); err != nil {
			t.Fatal(err)
		}
	}

	// Week of Monday 2025-03-03.
	user("bare", "UTC", "2025-03-03T10:00:00Z")
	failed := user("failed", "UTC", "2025-03-04T10:00:00Z")
	plan(failed, answer(failed), "failed", "2025-03-04T11:00:00Z", "2025-03-04T11:01:00Z")
	// Sunday 22:30 UTC is already Monday 2025-03-10 in Moscow: next week's cohort.
	active := user("active", "Europe/Moscow", "2025-03-09T22:30:00Z")
	p := plan(active, answer(active), "ready", "2025-03-09T22:40:00Z", "2025-03-09T22:40:12Z")
	checkin(active, p, "2025-03-10", 2) // day 0
	checkin(active, p, "2025-03-23", 1) // day 13 locally (14 by the UTC date): week 1
	checkin(active, p, "2025-03-24", 0) // day 14, nothing done: not week 2
	// A zone our Go code accepts but Postgres may not know (simulated with a
	// name no database has): falls back to Europe/Moscow instead of failing.
	odd := user("odd", "UTC", "2025-03-04T21:30:00Z") // 2025-03-05 00:30 in Moscow
	if _, err := pool.Exec(ctx, `UPDATE users SET timezone = 'Mars/Olympus' WHERE id = $1`, odd); err != nil {
		t.Fatal(err)
	}
	// Left out: a team address, a test domain, and a signup outside the period.
	team := user("team", "UTC", "2025-03-05T10:00:00Z")
	tp := plan(team, answer(team), "ready", "2025-03-05T10:00:00Z", "2025-03-05T10:09:00Z")
	checkin(team, tp, "2025-03-12", 1)
	user("qa", "UTC", "2025-03-06T10:00:00Z")
	user("early", "UTC", "2025-02-20T10:00:00Z")

	exclusions := metrics.NewExclusions([]string{"team-" + run + "@team.example", "@qa-" + run + ".test"})
	service := metrics.NewService(metrics.NewRepository(pool), exclusions)
	rep, err := service.Report(ctx, at("2025-03-01T00:00:00Z"), at("2025-03-31T00:00:00Z"), at("2025-06-01T12:00:00Z"))
	if err != nil {
		t.Fatal(err)
	}

	f := rep.Funnel
	if f.Registered != 4 || f.Questionnaire.Users != 2 || f.PlanReady.Users != 1 || f.FirstCheckin.Users != 1 {
		t.Fatalf("funnel = %+v", f)
	}
	if f.ActiveDay7.Eligible != 4 || f.ActiveDay7.Users != 1 || rateOf(f.ActiveDay7.Rate) != 0.25 {
		t.Errorf("active day 7 = %+v", f.ActiveDay7)
	}
	if len(rep.Cohorts) != 2 {
		t.Fatalf("cohorts = %+v", rep.Cohorts)
	}
	first, second := rep.Cohorts[0], rep.Cohorts[1]
	if first.Week.Format("2006-01-02") != "2025-03-03" || first.Users != 3 || first.PlanReady.Users != 0 {
		t.Errorf("first cohort = %+v", first)
	}
	if second.Week.Format("2006-01-02") != "2025-03-10" || second.Users != 1 ||
		second.Week1.Users != 1 || second.Week2.Users != 0 || second.Week2.Eligible != 1 {
		t.Errorf("second cohort = %+v", second)
	}
	g := rep.Generation
	if g.Ready != 1 || g.Failed != 1 || g.InProgress != 0 || rateOf(g.FailureRate) != 0.5 || rateOf(g.MedianSeconds) != 12 {
		t.Errorf("generation = %+v (failure %v, median %v)", g, rateOf(g.FailureRate), rateOf(g.MedianSeconds))
	}
}

func rateOf(p *float64) float64 {
	if p == nil {
		return -1
	}
	return *p
}
