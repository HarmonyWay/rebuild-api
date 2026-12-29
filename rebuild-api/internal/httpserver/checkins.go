package httpserver

import (
	"errors"
	"net/http"
	"sort"
	"time"

	"github.com/HarmonyWay/rebuild-api/internal/checkins"
	"github.com/HarmonyWay/rebuild-api/internal/plans"
)

type checkinRequest struct {
	Completed []string `json:"completed"`
	Note      string   `json:"note"`
}

type checkinView struct {
	Date      string    `json:"date"`
	Completed []string  `json:"completed"`
	Note      string    `json:"note"`
	UpdatedAt time.Time `json:"updated_at"`
}

type habitView struct {
	Key         string `json:"key"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Frequency   string `json:"frequency"`
}

type dayView struct {
	Date      string `json:"date"`
	Completed int    `json:"completed"`
	Total     int    `json:"total"`
}

type overviewView struct {
	Date    string       `json:"date"`
	Habits  []habitView  `json:"habits"`
	Today   *checkinView `json:"today"`
	Streak  streakView   `json:"streak"`
	History []dayView    `json:"history"`
}

type streakView struct {
	Current int `json:"current"`
	Longest int `json:"longest"`
}

func (s *server) checkIn(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	var in checkinRequest
	if !readJSON(w, r, &in) {
		return
	}
	c, err := s.checkins.CheckIn(r.Context(), currentUser(r), checkins.Input(in))
	if err != nil {
		s.checkinError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toCheckinView(c))
}

func (s *server) checkinOverview(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	o, err := s.checkins.Overview(r.Context(), currentUser(r))
	if err != nil {
		s.checkinError(w, r, err)
		return
	}
	v := overviewView{
		Date:    checkins.FormatDate(o.Date),
		Habits:  make([]habitView, 0, len(o.Habits)),
		Streak:  streakView{Current: o.Current, Longest: o.Longest},
		History: make([]dayView, 0, len(o.History)),
	}
	for _, h := range o.Habits {
		v.Habits = append(v.Habits, toHabitView(h))
	}
	if o.Today != nil {
		today := toCheckinView(*o.Today)
		v.Today = &today
	}
	for _, d := range o.History {
		v.History = append(v.History, dayView{Date: checkins.FormatDate(d.Date), Completed: d.Completed, Total: d.Total})
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *server) checkinError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, checkins.ErrUnknownHabit):
		writeError(w, http.StatusBadRequest, "unknown_habit")
	case errors.Is(err, checkins.ErrDuplicate):
		writeError(w, http.StatusBadRequest, "duplicate_habit")
	case errors.Is(err, checkins.ErrNoteTooLong):
		writeError(w, http.StatusBadRequest, "note_too_long")
	case errors.Is(err, checkins.ErrDayClosed):
		writeError(w, http.StatusConflict, "day_closed")
	case errors.Is(err, checkins.ErrPlanRequired):
		writeError(w, http.StatusConflict, "plan_required")
	case errors.Is(err, checkins.ErrAccessDenied):
		writeError(w, http.StatusForbidden, "subscription_required")
	default:
		s.internalError(w, r, err)
	}
}

func toCheckinView(c checkins.Checkin) checkinView {
	done := []string{}
	for key, ok := range c.Habits {
		if ok {
			done = append(done, key)
		}
	}
	sort.Strings(done)
	return checkinView{Date: checkins.FormatDate(c.Date), Completed: done, Note: c.Note, UpdatedAt: c.UpdatedAt}
}

func toHabitView(h plans.Habit) habitView {
	return habitView{Key: h.Key, Title: h.Title, Description: h.Description, Frequency: h.Frequency}
}
