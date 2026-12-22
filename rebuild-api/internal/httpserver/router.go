// Package httpserver exposes the HTTP transport independently of persistence and auth.
package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/HarmonyWay/rebuild-api.git/internal/plans"
)

var (
	ErrNotFound = errors.New("plan not found")
	ErrBusy     = errors.New("generation already in progress")
)

// PlanService must derive the blueprint from saved, validated questionnaire answers.
// Enqueue must atomically deduplicate active jobs for a user and return immediately.
// Current must scope its lookup to userID and enforce subscription access.
type PlanService interface {
	Enqueue(context.Context, string) (PlanView, error)
	Current(context.Context, string) (PlanView, error)
}

// Identity resolves a verified user from the request. Never trust a client user-ID header.
type Identity func(*http.Request) (string, bool)

// PlanView is the public representation; full content is deliberately absent.
// Paid content requires a separate subscription-aware representation later.
type PlanView struct {
	ID        string       `json:"id"`
	Status    string       `json:"status"`
	Content   *FreeContent `json:"content,omitempty"`
	ErrorCode string       `json:"error_code,omitempty"`
}

type FreeSection struct {
	Teaser   string   `json:"teaser"`
	ImageIDs []string `json:"image_ids,omitempty"`
}

type FreeContent struct {
	Summary  string      `json:"summary"`
	Haircut  FreeSection `json:"haircut"`
	Skincare FreeSection `json:"skincare"`
	Wardrobe FreeSection `json:"wardrobe"`
}

// FreePlan explicitly projects allowed fields rather than serializing paid details.
func FreePlan(content plans.PlanContent) *FreeContent {
	section := func(s plans.Section) FreeSection { return FreeSection{Teaser: s.Teaser, ImageIDs: s.ImageIDs} }
	return &FreeContent{Summary: content.Summary, Haircut: section(content.Haircut), Skincare: section(content.Skincare), Wardrobe: section(content.Wardrobe)}
}

func New(service PlanService, identity Identity) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		respond(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	handle := func(generate bool) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if identity == nil {
				fail(w, http.StatusServiceUnavailable, "auth_unavailable")
				return
			}
			userID, ok := identity(r)
			if !ok || userID == "" {
				fail(w, http.StatusUnauthorized, "unauthorized")
				return
			}
			if service == nil {
				fail(w, http.StatusServiceUnavailable, "plans_unavailable")
				return
			}
			var view PlanView
			var err error
			status := http.StatusOK
			if generate {
				// Inputs come from the server-side questionnaire, never a caller's blueprint.
				view, err = service.Enqueue(r.Context(), userID)
				status = http.StatusAccepted
			} else {
				view, err = service.Current(r.Context(), userID)
			}
			switch {
			case errors.Is(err, ErrNotFound):
				fail(w, http.StatusNotFound, "plan_not_found")
			case errors.Is(err, ErrBusy):
				fail(w, http.StatusConflict, "generation_in_progress")
			case err != nil:
				fail(w, http.StatusInternalServerError, "internal_error")
			default:
				if generate || view.Status == "queued" || view.Status == "generating" {
					w.Header().Set("Retry-After", "2")
				}
				respond(w, status, view)
			}
		}
	}
	mux.HandleFunc("POST /api/v1/plans/generate", handle(true))
	mux.HandleFunc("GET /api/v1/plans/current", handle(false))
	return mux
}

func fail(w http.ResponseWriter, status int, code string) {
	respond(w, status, map[string]string{"error": code})
}
func respond(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
