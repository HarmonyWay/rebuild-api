package checkins

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/HarmonyWay/rebuild-api/internal/auth/authtest"
)

func date(s string) time.Time {
	d, err := ParseDate(s)
	if err != nil {
		panic(err)
	}
	return d
}

func TestTodayInUserZone(t *testing.T) {
	ctx := context.Background()
	userStore := authtest.NewUsers()
	newUser := func(zone string) uuid.UUID {
		u, err := userStore.Create(ctx, uuid.NewString()+"@example.com", "hash", zone)
		if err != nil {
			t.Fatal(err)
		}
		return u.ID
	}
	s := NewService(nil, nil, userStore)
	tests := []struct {
		zone string
		now  time.Time
		want string
	}{
		// 22:00 UTC is already 01:00 the next day in Moscow (UTC+3).
		{"Europe/Moscow", time.Date(2026, 12, 25, 22, 0, 0, 0, time.UTC), "2026-12-26"},
		// 05:00 UTC is still 21:00 the day before in Los Angeles (UTC-8).
		{"America/Los_Angeles", time.Date(2026, 12, 25, 5, 0, 0, 0, time.UTC), "2026-12-24"},
		{"Asia/Almaty", time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC), "2026-12-25"},
		{"UTC", time.Date(2026, 12, 25, 23, 59, 0, 0, time.UTC), "2026-12-25"},
	}
	for _, tt := range tests {
		s.now = func() time.Time { return tt.now }
		got, err := s.today(ctx, newUser(tt.zone))
		if err != nil || FormatDate(got) != tt.want {
			t.Errorf("%s at %s: %s, %v; want %s", tt.zone, tt.now.Format(time.RFC3339), FormatDate(got), err, tt.want)
		}
	}
}

func TestParseDate(t *testing.T) {
	for _, bad := range []string{"", "25.12.2026", "2026-13-01", "2026-12-25T00:00:00Z", "2026-2-1"} {
		if _, err := ParseDate(bad); err == nil {
			t.Errorf("ParseDate(%q) accepted", bad)
		}
	}
}

func TestStreaks(t *testing.T) {
	today := date("2026-12-25")
	days := func(ds ...string) []time.Time {
		var out []time.Time
		for _, d := range ds {
			out = append(out, date(d))
		}
		return out
	}
	tests := []struct {
		name             string
		active           []time.Time
		current, longest int
	}{
		{"none", nil, 0, 0},
		{"today only", days("2026-12-25"), 1, 1},
		{"run ending yesterday is still alive", days("2026-12-22", "2026-12-23", "2026-12-24"), 3, 3},
		{"run ending two days ago is broken", days("2026-12-21", "2026-12-22", "2026-12-23"), 0, 3},
		{"gap resets", days("2026-12-18", "2026-12-19", "2026-12-20", "2026-12-21", "2026-12-24", "2026-12-25"), 2, 4},
		{"across a month", days("2026-11-30", "2026-12-01"), 0, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if c, l := streaks(tt.active, today); c != tt.current || l != tt.longest {
				t.Fatalf("streaks() = %d, %d; want %d, %d", c, l, tt.current, tt.longest)
			}
		})
	}
}
