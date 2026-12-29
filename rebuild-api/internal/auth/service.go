// Package auth handles registration, login and session tokens.
package auth

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/HarmonyWay/rebuild-api/internal/sessions"
	"github.com/HarmonyWay/rebuild-api/internal/users"
)

const (
	// SessionTTL is how long a session lives after the user was last active.
	SessionTTL = 30 * 24 * time.Hour
	// sessionRenewAfter limits renewals to one per day, not one per request.
	sessionRenewAfter = 24 * time.Hour
)

const (
	minPasswordChars = 8
	maxPasswordBytes = 72 // bcrypt does not accept more
	maxEmailBytes    = 254
	bcryptCost       = 12
)

var (
	ErrInvalidEmail       = errors.New("invalid email")
	ErrInvalidPassword    = errors.New("invalid password")
	ErrInvalidCredentials = errors.New("wrong email or password")
)

type UserStore interface {
	Create(ctx context.Context, email, passwordHash, timezone string) (users.User, error)
	ByEmail(ctx context.Context, email string) (users.User, error)
	ByID(ctx context.Context, id uuid.UUID) (users.User, error)
	SetTimezone(ctx context.Context, id uuid.UUID, timezone string) error
}

type SessionStore interface {
	Create(ctx context.Context, userID uuid.UUID, expiresAt time.Time) (sessions.Session, error)
	ByID(ctx context.Context, id uuid.UUID) (sessions.Session, error)
	Extend(ctx context.Context, id uuid.UUID, expiresAt time.Time) error
	Delete(ctx context.Context, id uuid.UUID) error
	DeleteExpired(ctx context.Context, userID uuid.UUID, now time.Time) error
}

// Session is a logged-in session as the HTTP layer sees it.
type Session struct {
	UserID uuid.UUID
	// Token is set when a new cookie must be sent: on login, and when an
	// active session has been extended.
	Token     string
	ExpiresAt time.Time
}

type Service struct {
	users    UserStore
	sessions SessionStore
	tokens   *Tokens
	now      func() time.Time
	// dummyHash is compared when the email is unknown, so the response time
	// does not reveal which emails are registered.
	dummyHash []byte
}

func NewService(userStore UserStore, sessionStore SessionStore, tokens *Tokens) (*Service, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte("dummy-password"), bcryptCost)
	if err != nil {
		return nil, fmt.Errorf("prepare dummy hash: %w", err)
	}
	return &Service{
		users: userStore, sessions: sessionStore, tokens: tokens,
		now: time.Now, dummyHash: hash,
	}, nil
}

// Register creates an account. timezone is the browser's IANA zone; an empty
// or unknown one falls back to users.DefaultTimezone rather than failing signup.
func (s *Service) Register(ctx context.Context, email, password, timezone string) (users.User, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return users.User{}, err
	}
	if utf8.RuneCountInString(password) < minPasswordChars || len(password) > maxPasswordBytes {
		return users.User{}, ErrInvalidPassword
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return users.User{}, fmt.Errorf("hash password: %w", err)
	}
	if !users.ValidTimezone(timezone) {
		timezone = users.DefaultTimezone
	}
	return s.users.Create(ctx, email, string(hash), timezone)
}

// Login checks the credentials. A valid timezone different from the stored
// one updates it, so moving or travelling is picked up; an unknown one is ignored.
func (s *Service) Login(ctx context.Context, email, password, timezone string) (users.User, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return users.User{}, ErrInvalidCredentials
	}
	user, err := s.users.ByEmail(ctx, email)
	if errors.Is(err, users.ErrNotFound) {
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(password))
		return users.User{}, ErrInvalidCredentials
	}
	if err != nil {
		return users.User{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return users.User{}, ErrInvalidCredentials
	}
	if timezone != user.Timezone && users.ValidTimezone(timezone) {
		if err := s.users.SetTimezone(ctx, user.ID, timezone); err != nil {
			return users.User{}, err
		}
		user.Timezone = timezone
	}
	return user, nil
}

// SetTimezone changes the user's time zone; it fails with users.ErrInvalidTimezone.
func (s *Service) SetTimezone(ctx context.Context, id uuid.UUID, timezone string) (users.User, error) {
	if !users.ValidTimezone(timezone) {
		return users.User{}, users.ErrInvalidTimezone
	}
	if err := s.users.SetTimezone(ctx, id, timezone); err != nil {
		return users.User{}, err
	}
	return s.users.ByID(ctx, id)
}

func (s *Service) User(ctx context.Context, id uuid.UUID) (users.User, error) {
	return s.users.ByID(ctx, id)
}

// StartSession logs the user in on a new device.
func (s *Service) StartSession(ctx context.Context, userID uuid.UUID) (Session, error) {
	now := s.now()
	// Old sessions are cleaned up here, so no background job is needed.
	if err := s.sessions.DeleteExpired(ctx, userID, now); err != nil {
		return Session{}, err
	}
	sess, err := s.sessions.Create(ctx, userID, now.Add(SessionTTL))
	if err != nil {
		return Session{}, err
	}
	return s.issue(sess)
}

// Authenticate checks a session token. It fails with ErrInvalidToken when the
// token is forged or expired, or when its session has been logged out. When
// the session is due for renewal it is extended and a new token is returned.
func (s *Service) Authenticate(ctx context.Context, token string) (Session, error) {
	claims, err := s.tokens.Verify(token)
	if err != nil {
		return Session{}, err
	}
	sess, err := s.sessions.ByID(ctx, claims.SessionID)
	if errors.Is(err, sessions.ErrNotFound) {
		return Session{}, ErrInvalidToken
	}
	if err != nil {
		return Session{}, err
	}
	now := s.now()
	if sess.UserID != claims.UserID || !now.Before(sess.ExpiresAt) {
		return Session{}, ErrInvalidToken
	}

	lastRenewed := sess.ExpiresAt.Add(-SessionTTL)
	if now.Sub(lastRenewed) < sessionRenewAfter {
		return Session{UserID: sess.UserID, ExpiresAt: sess.ExpiresAt}, nil
	}
	sess.ExpiresAt = now.Add(SessionTTL)
	if err := s.sessions.Extend(ctx, sess.ID, sess.ExpiresAt); err != nil {
		if errors.Is(err, sessions.ErrNotFound) { // logged out meanwhile
			return Session{}, ErrInvalidToken
		}
		return Session{}, err
	}
	return s.issue(sess)
}

// Logout ends the token's session. An invalid token has no session to end.
func (s *Service) Logout(ctx context.Context, token string) error {
	claims, err := s.tokens.Verify(token)
	if err != nil {
		return nil
	}
	return s.sessions.Delete(ctx, claims.SessionID)
}

func (s *Service) issue(sess sessions.Session) (Session, error) {
	token, err := s.tokens.Issue(Claims{UserID: sess.UserID, SessionID: sess.ID}, sess.ExpiresAt)
	if err != nil {
		return Session{}, fmt.Errorf("issue token: %w", err)
	}
	return Session{UserID: sess.UserID, Token: token, ExpiresAt: sess.ExpiresAt}, nil
}

func normalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	addr, err := mail.ParseAddress(email)
	// ParseAddress also accepts "Name <a@b.c>"; only a bare address is allowed.
	if err != nil || addr.Address != email || len(email) > maxEmailBytes {
		return "", ErrInvalidEmail
	}
	return email, nil
}
