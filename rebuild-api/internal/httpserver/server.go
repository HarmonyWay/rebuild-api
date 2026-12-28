// Package httpserver wires HTTP routes, middleware and handlers.
package httpserver

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/google/uuid"

	"github.com/HarmonyWay/rebuild-api/internal/auth"
	"github.com/HarmonyWay/rebuild-api/internal/checkins"
	"github.com/HarmonyWay/rebuild-api/internal/metrics"
	"github.com/HarmonyWay/rebuild-api/internal/plans"
)

type Deps struct {
	Log           *slog.Logger
	Auth          *auth.Service
	Questionnaire QuestionnaireStore
	Plans         *plans.Service
	Checkins      *checkins.Service
	Metrics       *metrics.Service
	// AdminUserIDs may open /admin endpoints.
	AdminUserIDs  []uuid.UUID
	PingDB        func(context.Context) error
	WebAppURL     string
	SecureCookies bool
	TrustProxy    bool
}

type server struct {
	log           *slog.Logger
	auth          *auth.Service
	questionnaire QuestionnaireStore
	plans         *plans.Service
	checkins      *checkins.Service
	metrics       *metrics.Service
	adminUserIDs  []uuid.UUID
	pingDB        func(context.Context) error
	secureCookies bool
}

func NewHandler(d Deps) http.Handler {
	s := &server{
		log: d.Log, auth: d.Auth, questionnaire: d.Questionnaire, plans: d.Plans, checkins: d.Checkins,
		metrics: d.Metrics, adminUserIDs: d.AdminUserIDs,
		pingDB: d.PingDB, secureCookies: d.SecureCookies,
	}

	r := chi.NewRouter()
	r.Use(s.logRequests, middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{d.WebAppURL},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
		AllowedHeaders:   []string{"Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", s.health)
		r.Get("/questionnaire/schema", s.questionnaireSchema)
		r.Post("/auth/logout", s.logout)

		r.Group(func(r chi.Router) {
			r.Use(newIPLimiter(d.TrustProxy).middleware)
			r.Post("/auth/register", s.register)
			r.Post("/auth/login", s.login)
		})

		r.Group(func(r chi.Router) {
			r.Use(s.requireAuth)
			r.Get("/me", s.me)
			r.Patch("/me", s.updateMe)
			r.Get("/questionnaire", s.getAnswers)
			r.Put("/questionnaire", s.saveAnswers)
			r.Post("/plans/generate", s.generatePlan)
			r.Get("/plans/current", s.currentPlan)
			r.Get("/checkins", s.checkinOverview)
			r.Put("/checkins/today", s.checkIn)

			r.Group(func(r chi.Router) {
				r.Use(s.requireAdmin)
				r.Get("/admin/metrics", s.adminMetrics)
			})
		})
	})
	return r
}

func (s *server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.pingDB(ctx); err != nil {
		s.log.ErrorContext(ctx, "health check failed", "error", err)
		writeError(w, http.StatusServiceUnavailable, "database_unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// logRequests never logs bodies or cookies: they hold passwords and tokens.
func (s *server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		s.log.InfoContext(r.Context(), "request",
			"method", r.Method, "path", r.URL.Path,
			"status", ww.Status(), "duration_ms", time.Since(start).Milliseconds())
	})
}

// currentUser is the user requireAuth let through.
func currentUser(r *http.Request) uuid.UUID {
	return r.Context().Value(userIDKey{}).(uuid.UUID)
}

func (s *server) internalError(w http.ResponseWriter, r *http.Request, err error) {
	s.log.ErrorContext(r.Context(), "request failed", "path", r.URL.Path, "error", err)
	writeError(w, http.StatusInternalServerError, "internal_error")
}

// noStore keeps personal responses out of browser and proxy caches.
func noStore(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
}
