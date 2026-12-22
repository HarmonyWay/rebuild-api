package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/HarmonyWay/rebuild-api/internal/auth/authtest"
)

// clock is a time source the test moves by hand.
type clock struct{ t time.Time }

func (c *clock) now() time.Time          { return c.t }
func (c *clock) advance(d time.Duration) { c.t = c.t.Add(d) }

func newTestService(t *testing.T) (*Service, *authtest.Sessions, *clock) {
	t.Helper()
	c := &clock{t: time.Now()}
	tokens := NewTokens(testSecret)
	tokens.now = c.now
	store := authtest.NewSessions()
	s, err := NewService(authtest.NewUsers(), store, tokens)
	if err != nil {
		t.Fatal(err)
	}
	s.now = c.now
	return s, store, c
}

func TestSessionRenewal(t *testing.T) {
	ctx := context.Background()
	s, _, c := newTestService(t)
	userID := uuid.New()

	start, err := s.StartSession(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}

	// Within the first day the session is not touched and no cookie is sent.
	c.advance(sessionRenewAfter - time.Minute)
	got, err := s.Authenticate(ctx, start.Token)
	if err != nil || got.UserID != userID || got.Token != "" {
		t.Fatalf("early Authenticate() = %+v, %v; want no renewal", got, err)
	}

	// After a day of use it is extended to a full TTL from now.
	c.advance(time.Minute)
	renewed, err := s.Authenticate(ctx, start.Token)
	if err != nil || renewed.Token == "" || !renewed.ExpiresAt.Equal(c.now().Add(SessionTTL)) {
		t.Fatalf("Authenticate() = %+v, %v; want renewal to %v", renewed, err, c.now().Add(SessionTTL))
	}

	// Past the first expiry, the renewed token still works and the old one does not:
	// its own JWT has expired even though the session lives on.
	c.advance(SessionTTL - time.Hour)
	if _, err := s.Authenticate(ctx, start.Token); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("old token: err = %v, want ErrInvalidToken", err)
	}
	if _, err := s.Authenticate(ctx, renewed.Token); err != nil {
		t.Fatalf("renewed token: %v", err)
	}
}

func TestSessionExpiresWithoutActivity(t *testing.T) {
	ctx := context.Background()
	s, store, c := newTestService(t)
	userID := uuid.New()
	sess, err := s.StartSession(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	c.advance(SessionTTL)
	if _, err := s.Authenticate(ctx, sess.Token); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("err = %v, want ErrInvalidToken", err)
	}

	// The next login removes the expired session.
	if _, err := s.StartSession(ctx, userID); err != nil {
		t.Fatal(err)
	}
	if n := store.Len(); n != 1 {
		t.Fatalf("%d sessions stored, want 1", n)
	}
}

func TestLogoutEndsOnlyThatSession(t *testing.T) {
	ctx := context.Background()
	s, _, _ := newTestService(t)
	userID := uuid.New()
	phone, _ := s.StartSession(ctx, userID)
	laptop, _ := s.StartSession(ctx, userID)

	if err := s.Logout(ctx, phone.Token); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Authenticate(ctx, phone.Token); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("logged-out token: err = %v, want ErrInvalidToken", err)
	}
	if _, err := s.Authenticate(ctx, laptop.Token); err != nil {
		t.Fatalf("other device: %v", err)
	}
	if err := s.Logout(ctx, "garbage"); err != nil {
		t.Fatalf("Logout(garbage) = %v, want nil", err)
	}
}

func TestSessionOfAnotherUserIsRejected(t *testing.T) {
	ctx := context.Background()
	s, _, c := newTestService(t)
	sess, _ := s.StartSession(ctx, uuid.New())
	claims, err := s.tokens.Verify(sess.Token)
	if err != nil {
		t.Fatal(err)
	}
	// A token naming someone else but pointing at this session must not work.
	forged, err := s.tokens.Issue(Claims{UserID: uuid.New(), SessionID: claims.SessionID}, c.now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Authenticate(ctx, forged); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("err = %v, want ErrInvalidToken", err)
	}
}
