package httpserver

import (
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/HarmonyWay/rebuild-api/internal/plans"
)

// pollAfter tells the frontend when to ask again about a plan in progress.
const pollAfter = "2"

// planView is what the user sees of a plan. Only the free part of the content
// is sent until subscriptions exist.
type planView struct {
	ID        uuid.UUID          `json:"id"`
	Status    string             `json:"status"`
	CreatedAt time.Time          `json:"created_at"`
	Content   *plans.FreeContent `json:"content,omitempty"`
	ErrorCode string             `json:"error_code,omitempty"`
}

func (s *server) generatePlan(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	if s.generationDisabled {
		writeError(w, http.StatusServiceUnavailable, "generation_unavailable")
		return
	}
	plan, err := s.plans.Enqueue(r.Context(), currentUser(r))
	switch {
	case errors.Is(err, plans.ErrQuestionnaireRequired):
		writeError(w, http.StatusConflict, "questionnaire_required")
	case errors.Is(err, plans.ErrBusy):
		w.Header().Set("Retry-After", pollAfter)
		writeError(w, http.StatusConflict, "generation_in_progress")
	case errors.Is(err, plans.ErrLimitReached):
		writeError(w, http.StatusTooManyRequests, "generation_limit_reached")
	case err != nil:
		s.internalError(w, r, err)
	default:
		w.Header().Set("Retry-After", pollAfter)
		writeJSON(w, http.StatusAccepted, toPlanView(plan))
	}
}

func (s *server) currentPlan(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	plan, err := s.plans.Current(r.Context(), currentUser(r))
	switch {
	case errors.Is(err, plans.ErrNotFound):
		writeError(w, http.StatusNotFound, "plan_not_found")
	case err != nil:
		s.internalError(w, r, err)
	default:
		if plan.Active() {
			w.Header().Set("Retry-After", pollAfter)
		}
		writeJSON(w, http.StatusOK, toPlanView(plan))
	}
}

func toPlanView(p plans.Plan) planView {
	v := planView{ID: p.ID, Status: p.Status, CreatedAt: p.CreatedAt, ErrorCode: p.ErrorCode}
	if p.Status == plans.StatusReady && p.Content != nil {
		free := plans.Free(*p.Content)
		v.Content = &free
	}
	return v
}
