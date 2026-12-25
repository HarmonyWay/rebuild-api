package httpserver

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/HarmonyWay/rebuild-api/internal/auth"
	"github.com/HarmonyWay/rebuild-api/internal/users"
)

const sessionCookie = "rebuild_session"

type userIDKey struct{}

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type userResponse struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *server) register(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if !readJSON(w, r, &in) {
		return
	}
	user, err := s.auth.Register(r.Context(), in.Email, in.Password)
	if err != nil {
		s.authError(w, r, err)
		return
	}
	s.startSession(w, r, user, http.StatusCreated)
}

func (s *server) login(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if !readJSON(w, r, &in) {
		return
	}
	user, err := s.auth.Login(r.Context(), in.Email, in.Password)
	if err != nil {
		s.authError(w, r, err)
		return
	}
	s.startSession(w, r, user, http.StatusOK)
}

// logout ends this device's session; other devices stay logged in. The cookie
// is cleared only once the session is gone: if revoking fails, the browser
// keeps the cookie and can retry, instead of leaving a live session behind.
func (s *server) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		if err := s.auth.Logout(r.Context(), cookie.Value); err != nil {
			s.authError(w, r, err)
			return
		}
	}
	s.setCookie(w, "", -1)
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) me(w http.ResponseWriter, r *http.Request) {
	id := r.Context().Value(userIDKey{}).(uuid.UUID)
	user, err := s.auth.User(r.Context(), id)
	if err != nil {
		s.authError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toUserResponse(user))
}

// requireAuth lets through only requests with a live session. When the
// session has been extended, the response carries the renewed cookie.
func (s *server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(sessionCookie)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		sess, err := s.auth.Authenticate(r.Context(), cookie.Value)
		if errors.Is(err, auth.ErrInvalidToken) {
			s.setCookie(w, "", -1)
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		if err != nil {
			s.authError(w, r, err)
			return
		}
		if sess.Token != "" {
			s.setCookie(w, sess.Token, int(auth.SessionTTL.Seconds()))
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userIDKey{}, sess.UserID)))
	})
}

func (s *server) startSession(w http.ResponseWriter, r *http.Request, user users.User, status int) {
	sess, err := s.auth.StartSession(r.Context(), user.ID)
	if err != nil {
		s.authError(w, r, err)
		return
	}
	s.setCookie(w, sess.Token, int(auth.SessionTTL.Seconds()))
	writeJSON(w, status, toUserResponse(user))
}

func (s *server) setCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   s.secureCookies,
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *server) authError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, auth.ErrInvalidEmail):
		writeError(w, http.StatusBadRequest, "invalid_email")
	case errors.Is(err, auth.ErrInvalidPassword):
		writeError(w, http.StatusBadRequest, "invalid_password")
	case errors.Is(err, users.ErrEmailTaken):
		writeError(w, http.StatusConflict, "email_taken")
	case errors.Is(err, auth.ErrInvalidCredentials):
		writeError(w, http.StatusUnauthorized, "invalid_credentials")
	case errors.Is(err, users.ErrNotFound): // valid token, but the account is gone
		writeError(w, http.StatusUnauthorized, "unauthorized")
	default:
		s.log.ErrorContext(r.Context(), "auth request failed", "path", r.URL.Path, "error", err)
		writeError(w, http.StatusInternalServerError, "internal_error")
	}
}

func toUserResponse(u users.User) userResponse {
	return userResponse{ID: u.ID, Email: u.Email, CreatedAt: u.CreatedAt}
}
