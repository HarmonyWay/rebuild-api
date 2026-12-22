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

	"github.com/HarmonyWay/rebuild-api/internal/auth"
)

type Deps struct {
	Log           *slog.Logger
	Auth          *auth.Service
	PingDB        func(context.Context) error
	WebAppURL     string
	SecureCookies bool
	TrustProxy    bool
}

type server struct {
	log           *slog.Logger
	auth          *auth.Service
	pingDB        func(context.Context) error
	secureCookies bool
}

func NewHandler(d Deps) http.Handler {
	s := &server{log: d.Log, auth: d.Auth, pingDB: d.PingDB, secureCookies: d.SecureCookies}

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
		r.Post("/auth/logout", s.logout)

		r.Group(func(r chi.Router) {
			r.Use(newIPLimiter(d.TrustProxy).middleware)
			r.Post("/auth/register", s.register)
			r.Post("/auth/login", s.login)
		})

		r.Group(func(r chi.Router) {
			r.Use(s.requireAuth)
			r.Get("/me", s.me)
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
