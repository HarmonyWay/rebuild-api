package metrics

import (
	"context"
	"time"

	"github.com/HarmonyWay/rebuild-api/internal/checkins"
	"github.com/HarmonyWay/rebuild-api/internal/users"
)

type Service struct {
	repo       *Repository
	exclusions Exclusions
}

func NewService(repo *Repository, exclusions Exclusions) *Service {
	return &Service{repo: repo, exclusions: exclusions}
}

// Report covers users registered on the UTC dates from to to, inclusive.
// asOf is "now": it decides which cohorts are old enough for each window.
func (s *Service) Report(ctx context.Context, from, to, asOf time.Time) (Report, error) {
	end := to.AddDate(0, 0, 1)
	rows, err := s.repo.Users(ctx, s.exclusions, from, end)
	if err != nil {
		return Report{}, err
	}
	gen, err := s.repo.Generation(ctx, s.exclusions, from, end)
	if err != nil {
		return Report{}, err
	}

	us := make([]UserRow, 0, len(rows))
	for _, r := range rows {
		loc, err := users.Location(r.Timezone)
		if err != nil {
			loc, _ = users.Location(users.DefaultTimezone)
		}
		regDate := checkins.LocalDate(r.CreatedAt, loc)
		u := UserRow{
			RegDate:  regDate,
			Age:      daysBetween(regDate, checkins.LocalDate(asOf, loc)),
			Answered: r.Answered, HasPlan: r.HasPlan,
		}
		for _, d := range r.ActiveDates {
			u.ActiveDays = append(u.ActiveDays, daysBetween(regDate, d))
		}
		us = append(us, u)
	}
	funnel, cohorts := Build(us)
	return Report{From: from, To: to, Funnel: funnel, Cohorts: cohorts, Generation: gen}, nil
}

// daysBetween counts calendar days from a to b; both are dates at midnight UTC.
func daysBetween(a, b time.Time) int {
	b = time.Date(b.Year(), b.Month(), b.Day(), 0, 0, 0, 0, time.UTC)
	return int(b.Sub(a).Hours() / 24)
}
