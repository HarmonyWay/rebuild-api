// Package metrics reports the product funnel and retention from the data the
// app already keeps: users, questionnaire answers, plans and check-ins.
package metrics

import (
	"math"
	"slices"
	"time"
)

// Retention windows, in days since registration (the registration day is 0).
// A user counts as retained in a window if they checked in at least one
// habit on any day of it.
var (
	Week1 = Window{From: 7, To: 13} // "active on day 7"
	Week2 = Window{From: 14, To: 20}
	Week4 = Window{From: 28, To: 34}
)

type Window struct{ From, To int }

// UserRow is what the report needs to know about one registered user.
type UserRow struct {
	// RegDate is the registration date in the user's time zone.
	RegDate time.Time
	// Age is how many days have passed since RegDate in the user's time zone.
	Age      int
	Answered bool
	HasPlan  bool
	// ActiveDays are days since registration with at least one habit done.
	ActiveDays []int
}

// Report is the funnel and retention of users registered from From to To.
type Report struct {
	From, To   time.Time
	Funnel     Funnel
	Cohorts    []Cohort
	Generation Generation
}

type Funnel struct {
	Registered    int
	Questionnaire Step
	PlanReady     Step
	FirstCheckin  Step
	ActiveDay7    Retention
}

// Step is how many users reached a step and their share of the registered.
type Step struct {
	Users int
	Rate  *float64 // nil when nobody registered
}

// Retention counts only users old enough for the window to be over, so a
// cohort that has not reached it yet does not show as 0%.
type Retention struct {
	Eligible int
	Users    int
	Rate     *float64 // nil when nobody is eligible yet
}

// Cohort is the users registered in one week (Monday to Sunday, local dates).
type Cohort struct {
	Week         time.Time
	Users        int
	PlanReady    Step
	FirstCheckin Step
	Week1        Retention
	Week2        Retention
	Week4        Retention
}

// Generation is the health of plan generation over the period.
type Generation struct {
	Ready, Failed, InProgress int
	FailureRate               *float64 // failed / finished; nil if none finished
	MedianSeconds             *float64 // of ready plans; nil if none
}

// Build aggregates the users into a report.
func Build(users []UserRow) (Funnel, []Cohort) {
	var f funnelCounter
	cohorts := map[time.Time]*funnelCounter{}
	for _, u := range users {
		f.add(u)
		week := weekStart(u.RegDate)
		if cohorts[week] == nil {
			cohorts[week] = &funnelCounter{}
		}
		cohorts[week].add(u)
	}

	funnel := Funnel{
		Registered:    f.users,
		Questionnaire: step(f.answered, f.users),
		PlanReady:     step(f.withPlan, f.users),
		FirstCheckin:  step(f.checkedIn, f.users),
		ActiveDay7:    f.retention[0].result(),
	}
	out := make([]Cohort, 0, len(cohorts))
	for week, c := range cohorts {
		out = append(out, Cohort{
			Week: week, Users: c.users,
			PlanReady:    step(c.withPlan, c.users),
			FirstCheckin: step(c.checkedIn, c.users),
			Week1:        c.retention[0].result(),
			Week2:        c.retention[1].result(),
			Week4:        c.retention[2].result(),
		})
	}
	slices.SortFunc(out, func(a, b Cohort) int { return a.Week.Compare(b.Week) })
	return funnel, out
}

var windows = [3]Window{Week1, Week2, Week4}

type funnelCounter struct {
	users, answered, withPlan, checkedIn int
	retention                            [3]retentionCounter
}

type retentionCounter struct{ eligible, users int }

func (c *funnelCounter) add(u UserRow) {
	c.users++
	if u.Answered {
		c.answered++
	}
	if u.HasPlan {
		c.withPlan++
	}
	if len(u.ActiveDays) > 0 {
		c.checkedIn++
	}
	for i, w := range windows {
		if u.Age <= w.To { // the window is not over yet
			continue
		}
		c.retention[i].eligible++
		if slices.ContainsFunc(u.ActiveDays, func(d int) bool { return d >= w.From && d <= w.To }) {
			c.retention[i].users++
		}
	}
}

func (r retentionCounter) result() Retention {
	return Retention{Eligible: r.eligible, Users: r.users, Rate: rate(r.users, r.eligible)}
}

func step(n, of int) Step { return Step{Users: n, Rate: rate(n, of)} }

// rate is n/of rounded to 0.1%, or nil when of is 0.
func rate(n, of int) *float64 {
	if of == 0 {
		return nil
	}
	r := math.Round(float64(n)/float64(of)*1000) / 1000
	return &r
}

// weekStart is the Monday of d's week.
func weekStart(d time.Time) time.Time {
	return d.AddDate(0, 0, -((int(d.Weekday()) + 6) % 7))
}
