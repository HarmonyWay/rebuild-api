package checkins_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/HarmonyWay/rebuild-api/internal/auth/authtest"
	"github.com/HarmonyWay/rebuild-api/internal/checkins"
	"github.com/HarmonyWay/rebuild-api/internal/checkins/checkinstest"
	"github.com/HarmonyWay/rebuild-api/internal/plans"
	"github.com/HarmonyWay/rebuild-api/internal/plans/planstest"
)

// readyPlan gives the user a generated plan with habits a, b and c.
func readyPlan(t *testing.T, store *planstest.Store, user uuid.UUID) plans.Plan {
	t.Helper()
	ctx := context.Background()
	p, err := store.Create(ctx, user, uuid.New(), plans.Blueprint{HabitKeys: []string{"a", "b", "c"}})
	if err != nil {
		t.Fatal(err)
	}
	claimed, _, _ := store.Claim(ctx)
	if err := store.Complete(ctx, claimed.Lease(), planstest.Content(p.Blueprint), plans.Usage{}); err != nil {
		t.Fatal(err)
	}
	return store.Get(p.ID)
}

func today() string { return checkins.FormatDate(time.Now().UTC()) }

// newUser creates a user living in UTC, so "today" is today() for them.
func newUser(t *testing.T) (*authtest.Users, uuid.UUID) {
	t.Helper()
	store := authtest.NewUsers()
	u, err := store.Create(context.Background(), uuid.NewString()+"@example.com", "hash", "UTC")
	if err != nil {
		t.Fatal(err)
	}
	return store, u.ID
}

func TestCheckIn(t *testing.T) {
	ctx := context.Background()
	userStore, user := newUser(t)
	planStore, store := planstest.New(), checkinstest.New()
	s := checkins.NewService(store, planStore, userStore)

	if _, err := s.CheckIn(ctx, user, checkins.Input{}); !errors.Is(err, checkins.ErrPlanRequired) {
		t.Fatalf("without a plan: err = %v", err)
	}
	plan := readyPlan(t, planStore, user)
	// A newer plan still generating does not take the habits away.
	planStore.Create(ctx, user, uuid.New(), plans.Blueprint{HabitKeys: []string{"x", "y", "z"}})

	errs := map[string]checkins.Input{
		"unknown habit": {Completed: []string{"x"}},
		"duplicate":     {Completed: []string{"a", "a"}},
		"long note":     {Note: strings.Repeat("я", 501)},
	}
	want := map[string]error{
		"unknown habit": checkins.ErrUnknownHabit, "duplicate": checkins.ErrDuplicate, "long note": checkins.ErrNoteTooLong,
	}
	for name, in := range errs {
		if _, err := s.CheckIn(ctx, user, in); !errors.Is(err, want[name]) {
			t.Errorf("%s: err = %v, want %v", name, err, want[name])
		}
	}

	c, err := s.CheckIn(ctx, user, checkins.Input{Completed: []string{"a"}, Note: "ок"})
	if err != nil {
		t.Fatal(err)
	}
	if c.PlanID != plan.ID || len(c.Habits) != 3 || !c.Habits["a"] || c.Habits["b"] || c.Completed() != 1 {
		t.Fatalf("unexpected check-in: %+v", c)
	}
	// Checking in again the same day replaces the day.
	if c, err = s.CheckIn(ctx, user, checkins.Input{Completed: []string{"b", "c"}}); err != nil || c.Completed() != 2 || c.Habits["a"] {
		t.Fatalf("second check-in: %+v, %v", c, err)
	}
}

func TestOverview(t *testing.T) {
	ctx := context.Background()
	userStore, user := newUser(t)
	planStore, store := planstest.New(), checkinstest.New()
	s := checkins.NewService(store, planStore, userStore)
	readyPlan(t, planStore, user)

	todayDate, _ := checkins.ParseDate(today())
	day := func(n int) time.Time { return todayDate.AddDate(0, 0, -n) }
	// Done 4 and 3 days ago, nothing 2 days ago, an empty check-in yesterday, done today.
	store.Put(user, day(4), map[string]bool{"a": true, "b": false})
	store.Put(user, day(3), map[string]bool{"a": true, "b": true})
	store.Put(user, day(1), map[string]bool{"a": false, "b": false})
	store.Put(user, day(40), map[string]bool{"a": true}) // outside the history window

	o, err := s.Overview(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	if o.Today != nil || o.Current != 0 || o.Longest != 2 {
		t.Fatalf("before today: today %v, current %d, longest %d", o.Today, o.Current, o.Longest)
	}
	if _, err := s.CheckIn(ctx, user, checkins.Input{Completed: []string{"a"}}); err != nil {
		t.Fatal(err)
	}
	o, err = s.Overview(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	if o.Today == nil || o.Current != 1 || o.Longest != 2 || len(o.Habits) != 3 {
		t.Fatalf("after today: %+v", o)
	}
	if len(o.History) != checkins.HistoryDays || !o.History[len(o.History)-1].Date.Equal(todayDate) {
		t.Fatalf("history has %d days ending %v", len(o.History), o.History[len(o.History)-1].Date)
	}
	last := o.History[len(o.History)-5:] // 4 days ago .. today
	got := []int{last[0].Completed, last[1].Completed, last[2].Total, last[3].Completed, last[4].Completed}
	if want := []int{1, 2, 0, 0, 1}; !equal(got, want) {
		t.Fatalf("history tail = %v, want %v", got, want)
	}
}

func equal(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// The review scenario: check in from Kiritimati (UTC+14), where it is already
// tomorrow, then move to UTC, where it is still today. Today is closed.
func TestTimezoneSwitchCannotReopenEarlierDay(t *testing.T) {
	ctx := context.Background()
	userStore, user := newUser(t) // lives in UTC now
	planStore, store := planstest.New(), checkinstest.New()
	s := checkins.NewService(store, planStore, userStore)
	readyPlan(t, planStore, user)

	todayDate, _ := checkins.ParseDate(today())
	store.Put(user, todayDate.AddDate(0, 0, 1), map[string]bool{"a": true})
	if _, err := s.CheckIn(ctx, user, checkins.Input{Completed: []string{"a"}}); !errors.Is(err, checkins.ErrDayClosed) {
		t.Fatalf("err = %v, want ErrDayClosed", err)
	}

	// The same day can still be changed, and the next day is open.
	store2 := checkinstest.New()
	s = checkins.NewService(store2, planStore, userStore)
	store2.Put(user, todayDate, map[string]bool{"a": true})
	store2.Put(user, todayDate.AddDate(0, 0, -1), map[string]bool{"a": true})
	if _, err := s.CheckIn(ctx, user, checkins.Input{Completed: []string{"b"}}); err != nil {
		t.Fatalf("re-check-in today: %v", err)
	}
}
