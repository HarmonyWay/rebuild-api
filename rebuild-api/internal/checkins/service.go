package checkins

import (
	"context"
	"errors"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/HarmonyWay/rebuild-api/internal/plans"
	"github.com/HarmonyWay/rebuild-api/internal/users"
)

// HistoryDays is how many days, today included, the overview covers.
const HistoryDays = 30

const maxNoteRunes = 500

var (
	ErrPlanRequired = errors.New("a generated plan is required")
	ErrUnknownHabit = errors.New("habit is not in the plan")
	ErrDuplicate    = errors.New("habit listed twice")
	ErrNoteTooLong  = errors.New("note is too long")
	ErrAccessDenied = errors.New("habit tracking is not available")
	// ErrDayClosed means the user already checked in on a later day: switching
	// to a time zone where it is still yesterday does not reopen yesterday.
	ErrDayClosed     = errors.New("a later day is already checked in")
	errMissingHabits = errors.New("plan has no habits")
)

type Store interface {
	// Save stores today's check-in atomically; ErrDayClosed if a later day
	// is already checked in.
	Save(ctx context.Context, c Checkin) (Checkin, error)
	Between(ctx context.Context, userID uuid.UUID, from, to time.Time) ([]Checkin, error)
	ActiveDates(ctx context.Context, userID uuid.UUID, to time.Time) ([]time.Time, error)
}

type PlanSource interface {
	LatestReady(ctx context.Context, userID uuid.UUID) (plans.Plan, error)
	ReadyByID(ctx context.Context, userID, id uuid.UUID) (plans.Plan, error)
}

type UserSource interface {
	ByID(ctx context.Context, id uuid.UUID) (users.User, error)
}

type Service struct {
	store Store
	plans PlanSource
	users UserSource
	now   func() time.Time
}

func NewService(store Store, plans PlanSource, users UserSource) *Service {
	return &Service{store: store, plans: plans, users: users, now: time.Now}
}

// Input is a check-in as the user sends it.
type Input struct {
	Completed []string
	Note      string
}

// CheckIn saves today's check-in against the user's current plan. "Today" is
// the date in the user's time zone, so no other day can be checked in.
func (s *Service) CheckIn(ctx context.Context, userID uuid.UUID, in Input) (Checkin, error) {
	date, err := s.today(ctx, userID)
	if err != nil {
		return Checkin{}, err
	}
	if utf8.RuneCountInString(in.Note) > maxNoteRunes {
		return Checkin{}, ErrNoteTooLong
	}
	existing, err := s.checkinOn(ctx, userID, date)
	if err != nil {
		return Checkin{}, err
	}
	plan, err := s.trackedPlan(ctx, userID, existing)
	if err != nil {
		return Checkin{}, err
	}

	habits := make(map[string]bool, len(plan.Content.Habits))
	for _, h := range plan.Content.Habits {
		habits[h.Key] = false
	}
	for i, key := range in.Completed {
		if _, ok := habits[key]; !ok {
			return Checkin{}, ErrUnknownHabit
		}
		if slices.Contains(in.Completed[:i], key) {
			return Checkin{}, ErrDuplicate
		}
		habits[key] = true
	}
	return s.store.Save(ctx, Checkin{UserID: userID, PlanID: plan.ID, Date: date, Habits: habits, Note: in.Note})
}

// Overview is what the habit tracker screen shows.
type Overview struct {
	Date   time.Time
	Habits []plans.Habit
	// Today is nil until the user checks in today.
	Today   *Checkin
	Current int // days in a row up to today, or up to yesterday while today is still open
	Longest int
	// History has one entry per day, oldest first, ending today.
	History []Day
}

// Day is one day of history. Total is 0 on a day without a check-in.
type Day struct {
	Date      time.Time
	Completed int
	Total     int
}

// Overview reports the user's habits, today's check-in, streaks and history,
// with days in the user's time zone.
func (s *Service) Overview(ctx context.Context, userID uuid.UUID) (Overview, error) {
	today, err := s.today(ctx, userID)
	if err != nil {
		return Overview{}, err
	}
	from := today.AddDate(0, 0, -(HistoryDays - 1))
	recent, err := s.store.Between(ctx, userID, from, today)
	if err != nil {
		return Overview{}, err
	}
	var todays *Checkin
	if n := len(recent); n > 0 && recent[n-1].Date.Equal(today) {
		todays = &recent[n-1]
	}
	plan, err := s.trackedPlan(ctx, userID, todays)
	if err != nil {
		return Overview{}, err
	}
	active, err := s.store.ActiveDates(ctx, userID, today)
	if err != nil {
		return Overview{}, err
	}

	o := Overview{Date: today, Habits: plan.Content.Habits}
	byDate := make(map[time.Time]Checkin, len(recent))
	for _, c := range recent {
		byDate[c.Date] = c
	}
	for d := from; !d.After(today); d = d.AddDate(0, 0, 1) {
		day := Day{Date: d}
		if c, ok := byDate[d]; ok {
			day.Completed, day.Total = c.Completed(), len(c.Habits)
		}
		o.History = append(o.History, day)
	}
	o.Today = todays
	o.Current, o.Longest = streaks(active, today)
	return o, nil
}

// streaks counts runs of consecutive active days (sorted, oldest first).
// The current run may end today or yesterday: today is not lost before it ends.
func streaks(active []time.Time, today time.Time) (current, longest int) {
	run := 0
	var prev time.Time
	for i, d := range active {
		if i > 0 && d.Equal(prev.AddDate(0, 0, 1)) {
			run++
		} else {
			run = 1
		}
		longest = max(longest, run)
		prev = d
	}
	if len(active) > 0 && (prev.Equal(today) || prev.Equal(today.AddDate(0, 0, -1))) {
		current = run
	}
	return current, longest
}

// today is the current date in the user's time zone.
func (s *Service) today(ctx context.Context, userID uuid.UUID) (time.Time, error) {
	user, err := s.users.ByID(ctx, userID)
	if err != nil {
		return time.Time{}, err
	}
	loc, err := users.Location(user.Timezone)
	if err != nil { // only if the zone database lost a zone we stored
		loc, _ = users.Location(users.DefaultTimezone)
	}
	return LocalDate(s.now(), loc), nil
}

// checkinOn returns the user's check-in on date, or nil.
func (s *Service) checkinOn(ctx context.Context, userID uuid.UUID, date time.Time) (*Checkin, error) {
	found, err := s.store.Between(ctx, userID, date, date)
	if err != nil || len(found) == 0 {
		return nil, err
	}
	return &found[0], nil
}

// trackedPlan returns the plan whose habits the user tracks today. A day is
// pinned to the plan of its first check-in: a plan that becomes ready later
// that day takes over tomorrow, so today's habits and marks always match.
func (s *Service) trackedPlan(ctx context.Context, userID uuid.UUID, today *Checkin) (plans.Plan, error) {
	var (
		plan plans.Plan
		err  error
	)
	if today != nil {
		plan, err = s.plans.ReadyByID(ctx, userID, today.PlanID)
	}
	if today == nil || errors.Is(err, plans.ErrNotFound) {
		plan, err = s.plans.LatestReady(ctx, userID)
	}
	if errors.Is(err, plans.ErrNotFound) {
		return plans.Plan{}, ErrPlanRequired
	}
	if err != nil {
		return plans.Plan{}, err
	}
	if !canTrack(plan) {
		return plans.Plan{}, ErrAccessDenied
	}
	if plan.Content == nil || len(plan.Content.Habits) == 0 {
		return plans.Plan{}, errMissingHabits
	}
	return plan, nil
}

// canTrack decides who may use habit tracking. Everyone with a plan may for
// now; once subscriptions exist, check the user's subscription here.
func canTrack(plans.Plan) bool { return true }
