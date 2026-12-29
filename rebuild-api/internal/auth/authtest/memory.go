// Package authtest provides in-memory stores that replace PostgreSQL in tests.
package authtest

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/HarmonyWay/rebuild-api/internal/sessions"
	"github.com/HarmonyWay/rebuild-api/internal/users"
)

// Users is an in-memory auth.UserStore.
type Users struct {
	mu      sync.Mutex
	byEmail map[string]users.User
}

func NewUsers() *Users { return &Users{byEmail: map[string]users.User{}} }

func (m *Users) Create(_ context.Context, email, hash, timezone string) (users.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.byEmail[email]; ok {
		return users.User{}, users.ErrEmailTaken
	}
	u := users.User{ID: uuid.New(), Email: email, PasswordHash: hash, Timezone: timezone, CreatedAt: time.Now()}
	m.byEmail[email] = u
	return u, nil
}

func (m *Users) ByEmail(_ context.Context, email string) (users.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if u, ok := m.byEmail[email]; ok {
		return u, nil
	}
	return users.User{}, users.ErrNotFound
}

func (m *Users) ByID(_ context.Context, id uuid.UUID) (users.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, u := range m.byEmail {
		if u.ID == id {
			return u, nil
		}
	}
	return users.User{}, users.ErrNotFound
}

func (m *Users) SetTimezone(_ context.Context, id uuid.UUID, timezone string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for email, u := range m.byEmail {
		if u.ID == id {
			u.Timezone = timezone
			m.byEmail[email] = u
			return nil
		}
	}
	return users.ErrNotFound
}

// Delete removes the account but, unlike the database, keeps its sessions,
// so tests can check that a session of a deleted user is refused anyway.
func (m *Users) Delete(email string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.byEmail, email)
}

// Sessions is an in-memory auth.SessionStore.
type Sessions struct {
	mu   sync.Mutex
	byID map[uuid.UUID]sessions.Session
}

func NewSessions() *Sessions { return &Sessions{byID: map[uuid.UUID]sessions.Session{}} }

func (m *Sessions) Create(_ context.Context, userID uuid.UUID, expiresAt time.Time) (sessions.Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := sessions.Session{ID: uuid.New(), UserID: userID, ExpiresAt: expiresAt}
	m.byID[s.ID] = s
	return s, nil
}

func (m *Sessions) ByID(_ context.Context, id uuid.UUID) (sessions.Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.byID[id]
	if !ok {
		return sessions.Session{}, sessions.ErrNotFound
	}
	return s, nil
}

func (m *Sessions) Extend(_ context.Context, id uuid.UUID, expiresAt time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.byID[id]
	if !ok {
		return sessions.ErrNotFound
	}
	s.ExpiresAt = expiresAt
	m.byID[id] = s
	return nil
}

func (m *Sessions) Delete(_ context.Context, id uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.byID, id)
	return nil
}

func (m *Sessions) DeleteExpired(_ context.Context, userID uuid.UUID, now time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, s := range m.byID {
		if s.UserID == userID && !now.Before(s.ExpiresAt) {
			delete(m.byID, id)
		}
	}
	return nil
}

// Len reports how many sessions are stored.
func (m *Sessions) Len() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.byID)
}
