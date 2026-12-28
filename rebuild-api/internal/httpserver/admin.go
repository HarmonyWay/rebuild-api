package httpserver

import (
	"net/http"
	"slices"
	"time"

	"github.com/HarmonyWay/rebuild-api/internal/checkins"
	"github.com/HarmonyWay/rebuild-api/internal/metrics"
)

const (
	defaultMetricsDays = 56 // 8 weeks
	maxMetricsDays     = 366
)

// requireAdmin lets through only users listed in ADMIN_USER_IDS. It runs
// after requireAuth. Admins are matched by account id, never by email: signup
// does not verify the address, so an email would let anyone register it first.
func (s *server) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !slices.Contains(s.adminUserIDs, currentUser(r)) {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}
		next.ServeHTTP(w, r)
	})
}

type metricsView struct {
	From       string         `json:"from"`
	To         string         `json:"to"`
	Funnel     funnelView     `json:"funnel"`
	Cohorts    []cohortView   `json:"cohorts"`
	Generation generationView `json:"generation"`
}

type stepView struct {
	Users int      `json:"users"`
	Rate  *float64 `json:"rate"`
}

type retentionView struct {
	Eligible int      `json:"eligible"`
	Users    int      `json:"users"`
	Rate     *float64 `json:"rate"`
}

type funnelView struct {
	Registered    int           `json:"registered"`
	Questionnaire stepView      `json:"questionnaire"`
	PlanReady     stepView      `json:"plan_ready"`
	FirstCheckin  stepView      `json:"first_checkin"`
	ActiveDay7    retentionView `json:"active_day7"`
	// Paid stays null until payments exist.
	Paid *stepView `json:"paid"`
}

type cohortView struct {
	Week         string        `json:"week"`
	Users        int           `json:"users"`
	PlanReady    stepView      `json:"plan_ready"`
	FirstCheckin stepView      `json:"first_checkin"`
	Week1        retentionView `json:"week1"`
	Week2        retentionView `json:"week2"`
	Week4        retentionView `json:"week4"`
}

type generationView struct {
	Ready         int      `json:"ready"`
	Failed        int      `json:"failed"`
	InProgress    int      `json:"in_progress"`
	FailureRate   *float64 `json:"failure_rate"`
	MedianSeconds *float64 `json:"median_seconds"`
}

// adminMetrics reports the funnel and retention of users registered on the
// UTC dates from..to (inclusive; the last 8 weeks by default).
func (s *server) adminMetrics(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	now := time.Now()
	to := checkins.LocalDate(now, time.UTC)
	from := to.AddDate(0, 0, -(defaultMetricsDays - 1))
	for name, dst := range map[string]*time.Time{"from": &from, "to": &to} {
		if v := r.URL.Query().Get(name); v != "" {
			d, err := checkins.ParseDate(v)
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid_date")
				return
			}
			*dst = d
		}
	}
	if to.Before(from) || to.Sub(from) >= maxMetricsDays*24*time.Hour {
		writeError(w, http.StatusBadRequest, "invalid_range")
		return
	}

	rep, err := s.metrics.Report(r.Context(), from, to, now)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	v := metricsView{
		From: checkins.FormatDate(rep.From), To: checkins.FormatDate(rep.To),
		Funnel: funnelView{
			Registered:    rep.Funnel.Registered,
			Questionnaire: toStep(rep.Funnel.Questionnaire),
			PlanReady:     toStep(rep.Funnel.PlanReady),
			FirstCheckin:  toStep(rep.Funnel.FirstCheckin),
			ActiveDay7:    toRetention(rep.Funnel.ActiveDay7),
		},
		Cohorts: make([]cohortView, 0, len(rep.Cohorts)),
		Generation: generationView{
			Ready: rep.Generation.Ready, Failed: rep.Generation.Failed, InProgress: rep.Generation.InProgress,
			FailureRate: rep.Generation.FailureRate, MedianSeconds: rep.Generation.MedianSeconds,
		},
	}
	for _, c := range rep.Cohorts {
		v.Cohorts = append(v.Cohorts, cohortView{
			Week: checkins.FormatDate(c.Week), Users: c.Users,
			PlanReady: toStep(c.PlanReady), FirstCheckin: toStep(c.FirstCheckin),
			Week1: toRetention(c.Week1), Week2: toRetention(c.Week2), Week4: toRetention(c.Week4),
		})
	}
	writeJSON(w, http.StatusOK, v)
}

func toStep(s metrics.Step) stepView { return stepView{Users: s.Users, Rate: s.Rate} }

func toRetention(r metrics.Retention) retentionView {
	return retentionView{Eligible: r.Eligible, Users: r.Users, Rate: r.Rate}
}
