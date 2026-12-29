// Package checkinstest provides an in-memory check-in repository for tests.
package checkinstest

import (
	"context"
	"maps"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/HarmonyWay/rebuild-api/internal/checkins"
)

type key struct {
	user uuid.UUID
	date time.Time
}

type Store struct {
	mu   sync.Mutex
	days map[key]checkins.Checkin
}

func New() *Store { return &Store{days: map[key]checkins.Checkin{}} }

func (s *Store) Upsert(_ context.Context, c checkins.Checkin) (checkins.Checkin, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.put(c), nil
}

func (s *Store) put(c checkins.Checkin) checkins.Checkin {
	c.Habits = maps.Clone(c.Habits)
	c.UpdatedAt = time.Now()
	s.days[key{c.UserID, c.Date}] = c
	return c
}

func (s *Store) Between(_ context.Context, userID uuid.UUID, from, to time.Time) ([]checkins.Checkin, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []checkins.Checkin
	for k, c := range s.days {
		if k.user == userID && !k.date.Before(from) && !k.date.After(to) {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date.Before(out[j].Date) })
	return out, nil
}

func (s *Store) ActiveDates(_ context.Context, userID uuid.UUID, to time.Time) ([]time.Time, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []time.Time
	for k, c := range s.days {
		if k.user == userID && !k.date.After(to) && c.Completed() > 0 {
			out = append(out, k.date)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Before(out[j]) })
	return out, nil
}

func (s *Store) Save(_ context.Context, c checkins.Checkin) (checkins.Checkin, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k := range s.days {
		if k.user == c.UserID && k.date.After(c.Date) {
			return checkins.Checkin{}, checkins.ErrDayClosed
		}
	}
	return s.put(c), nil
}

// Put stores a check-in directly, bypassing the "only today" rule, to build history.
func (s *Store) Put(userID uuid.UUID, date time.Time, habits map[string]bool) {
	s.PutPlan(userID, uuid.Nil, date, habits)
}

// PutPlan is Put for a check-in against a given plan.
func (s *Store) PutPlan(userID, planID uuid.UUID, date time.Time, habits map[string]bool) {
	s.Upsert(context.Background(), checkins.Checkin{UserID: userID, PlanID: planID, Date: date, Habits: habits})
}
