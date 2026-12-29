// Package planstest provides an in-memory plan repository for tests.
package planstest

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/HarmonyWay/rebuild-api/internal/plans"
)

// Store is an in-memory plans.Store and jobs.PlanQueue.
type Store struct {
	mu    sync.Mutex
	plans []plans.Plan // in creation order
}

func New() *Store { return &Store{} }

func (s *Store) Create(_ context.Context, userID, responseID uuid.UUID, bp plans.Blueprint) (plans.Plan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.create(userID, responseID, bp)
}

func (s *Store) CreateWithinLimit(_ context.Context, userID, responseID uuid.UUID, bp plans.Blueprint, since time.Time, limit int) (plans.Plan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, p := range s.plans {
		if p.UserID == userID && p.Active() {
			return plans.Plan{}, plans.ErrBusy
		}
		if p.UserID == userID && p.CreatedAt.After(since) && p.Status != plans.StatusFailed {
			n++
		}
	}
	if n >= limit {
		return plans.Plan{}, plans.ErrLimitReached
	}
	return s.create(userID, responseID, bp)
}

func (s *Store) create(userID, responseID uuid.UUID, bp plans.Blueprint) (plans.Plan, error) {
	for _, p := range s.plans {
		if p.UserID == userID && p.Active() {
			return plans.Plan{}, plans.ErrBusy
		}
	}
	p := plans.Plan{
		ID: uuid.New(), UserID: userID, QuestionnaireResponseID: responseID,
		Status: plans.StatusQueued, Blueprint: bp, CreatedAt: time.Now(),
	}
	s.plans = append(s.plans, p)
	return p, nil
}

func (s *Store) Latest(_ context.Context, userID uuid.UUID) (plans.Plan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range slices.Backward(s.plans) {
		if p.UserID == userID {
			return p, nil
		}
	}
	return plans.Plan{}, plans.ErrNotFound
}

func (s *Store) LatestReady(_ context.Context, userID uuid.UUID) (plans.Plan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range slices.Backward(s.plans) {
		if p.UserID == userID && p.Status == plans.StatusReady {
			return p, nil
		}
	}
	return plans.Plan{}, plans.ErrNotFound
}

func (s *Store) ReadyByID(_ context.Context, userID, id uuid.UUID) (plans.Plan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.plans {
		if p.ID == id && p.UserID == userID && p.Status == plans.StatusReady {
			return p, nil
		}
	}
	return plans.Plan{}, plans.ErrNotFound
}

func (s *Store) Claim(context.Context) (plans.Plan, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, p := range s.plans {
		if p.Status == plans.StatusQueued {
			s.plans[i].Status = plans.StatusGenerating
			s.plans[i].Attempts++
			s.plans[i].LeaseID = uuid.New()
			return s.plans[i], true, nil
		}
	}
	return plans.Plan{}, false, nil
}

func (s *Store) Complete(_ context.Context, lease plans.Lease, content plans.PlanContent, usage plans.Usage) error {
	return s.update(lease, func(p *plans.Plan) {
		p.Status, p.Content = plans.StatusReady, &content
		p.Model, p.PromptTokens, p.CompletionTokens = usage.Model, usage.PromptTokens, usage.CompletionTokens
	})
}

func (s *Store) Fail(_ context.Context, lease plans.Lease, code, _ string) error {
	return s.update(lease, func(p *plans.Plan) { p.Status, p.ErrorCode = plans.StatusFailed, code })
}

func (s *Store) Requeue(_ context.Context, lease plans.Lease) error {
	return s.update(lease, func(p *plans.Plan) { p.Status = plans.StatusQueued; p.Attempts-- })
}

func (s *Store) RecoverStale(context.Context, time.Time, int, string) (int64, int64, error) {
	return 0, 0, nil
}

// update changes a plan generating under lease, like the SQL repository.
func (s *Store) update(lease plans.Lease, change func(*plans.Plan)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.plans {
		p := &s.plans[i]
		if p.ID == lease.PlanID && p.LeaseID == lease.ID && p.Status == plans.StatusGenerating {
			change(p)
			p.LeaseID = uuid.Nil
			return nil
		}
	}
	return plans.ErrNotFound
}

// Get returns a plan by id.
func (s *Store) Get(id uuid.UUID) plans.Plan {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.plans {
		if p.ID == id {
			return p
		}
	}
	return plans.Plan{}
}

// SetCreatedAt moves a plan in time, for limit tests.
func (s *Store) SetCreatedAt(id uuid.UUID, t time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.plans {
		if s.plans[i].ID == id {
			s.plans[i].CreatedAt = t
		}
	}
}

// Content returns a valid generated plan for bp: it uses bp's first three
// habit keys and none of its blocked actives.
func Content(bp plans.Blueprint) plans.PlanContent {
	section := func(area string) plans.Section {
		return plans.Section{
			Teaser:  "Бесплатный совет: " + area,
			Details: "Платная пошаговая инструкция: " + area,
		}
	}
	c := plans.PlanContent{
		Summary:  "Короткий персональный вывод о профиле.",
		Haircut:  section("стрижка"),
		Skincare: section("уход за кожей"),
		Wardrobe: section("гардероб"),
	}
	for _, key := range bp.HabitKeys[:3] {
		c.Habits = append(c.Habits, plans.Habit{
			Key: key, Title: "Привычка " + key, Description: "Описание привычки", Frequency: "daily",
		})
	}
	return c
}
