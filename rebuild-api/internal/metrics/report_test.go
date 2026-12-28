package metrics

import (
	"testing"
	"time"
)

func date(s string) time.Time {
	d, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return d
}

func rateOf(p *float64) float64 {
	if p == nil {
		return -1
	}
	return *p
}

func TestBuild(t *testing.T) {
	users := []UserRow{
		// Week of Mon 2026-11-02: four users, all old enough for week 4.
		{RegDate: date("2026-11-02"), Age: 50}, // left right after signing up
		{RegDate: date("2026-11-03"), Age: 49, Answered: true},
		{RegDate: date("2026-11-04"), Age: 48, Answered: true, HasPlan: true, ActiveDays: []int{0, 1}},
		{RegDate: date("2026-11-08"), Age: 44, Answered: true, HasPlan: true, ActiveDays: []int{0, 7, 13, 30}},
		// Week of Mon 2026-12-21: too young for any window.
		{RegDate: date("2026-12-21"), Age: 6, Answered: true, HasPlan: true, ActiveDays: []int{0, 6}},
	}
	f, cohorts := Build(users)

	if f.Registered != 5 || f.Questionnaire.Users != 4 || f.PlanReady.Users != 3 || f.FirstCheckin.Users != 3 {
		t.Fatalf("funnel = %+v", f)
	}
	if rateOf(f.Questionnaire.Rate) != 0.8 || rateOf(f.PlanReady.Rate) != 0.6 {
		t.Errorf("rates: questionnaire %v, plan %v", rateOf(f.Questionnaire.Rate), rateOf(f.PlanReady.Rate))
	}
	// Day 7 is counted only for the 4 users whose days 7–13 are over.
	if d7 := f.ActiveDay7; d7.Eligible != 4 || d7.Users != 1 || rateOf(d7.Rate) != 0.25 {
		t.Errorf("active day 7 = %+v (rate %v)", d7, rateOf(d7.Rate))
	}

	if len(cohorts) != 2 || !cohorts[0].Week.Equal(date("2026-11-02")) || !cohorts[1].Week.Equal(date("2026-12-21")) {
		t.Fatalf("cohorts = %+v", cohorts)
	}
	old := cohorts[0]
	if old.Users != 4 || old.FirstCheckin.Users != 2 || old.Week1.Users != 1 || old.Week2.Users != 0 || old.Week4.Users != 1 {
		t.Errorf("old cohort = %+v", old)
	}
	if rateOf(old.Week4.Rate) != 0.25 {
		t.Errorf("week 4 rate = %v", rateOf(old.Week4.Rate))
	}
	young := cohorts[1]
	if young.Week1.Eligible != 0 || young.Week1.Rate != nil || young.Week4.Rate != nil {
		t.Errorf("a young cohort must have no rate, not 0%%: %+v", young.Week1)
	}
}

func TestRetentionEligibility(t *testing.T) {
	// Day 13 is still in week 1, so at age 13 the window is not over.
	for age, eligible := range map[int]int{13: 0, 14: 1} {
		f, _ := Build([]UserRow{{RegDate: date("2026-11-02"), Age: age, ActiveDays: []int{8}}})
		if f.ActiveDay7.Eligible != eligible {
			t.Errorf("age %d: eligible %d, want %d", age, f.ActiveDay7.Eligible, eligible)
		}
	}
}

func TestBuildEmpty(t *testing.T) {
	f, cohorts := Build(nil)
	if f.Registered != 0 || f.Questionnaire.Rate != nil || len(cohorts) != 0 {
		t.Fatalf("empty report: %+v, %+v", f, cohorts)
	}
}

func TestWeekStart(t *testing.T) {
	for d, want := range map[string]string{
		"2026-12-21": "2026-12-21", // Monday
		"2026-12-27": "2026-12-21", // Sunday
		"2026-12-28": "2026-12-28",
	} {
		if got := weekStart(date(d)); !got.Equal(date(want)) {
			t.Errorf("weekStart(%s) = %s, want %s", d, got.Format("2006-01-02"), want)
		}
	}
}

func TestNewExclusions(t *testing.T) {
	e := NewExclusions([]string{"me@gmail.com", "@example.com"})
	if len(e.Emails) != 1 || e.Emails[0] != "me@gmail.com" || len(e.Domains) != 1 || e.Domains[0] != "@example.com" {
		t.Fatalf("%+v", e)
	}
}
