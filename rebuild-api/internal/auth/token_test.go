package auth

import (
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const testSecret = "0123456789abcdef0123456789abcdef"

func TestTokenRoundTrip(t *testing.T) {
	tokens := NewTokens(testSecret)
	want := Claims{UserID: uuid.New(), SessionID: uuid.New()}
	token, err := tokens.Issue(want, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	got, err := tokens.Verify(token)
	if err != nil || got != want {
		t.Fatalf("Verify() = %v, %v; want %v", got, err, want)
	}
}

func TestVerifyRejects(t *testing.T) {
	id := uuid.New()
	valid := jwt.RegisteredClaims{
		Issuer: issuer, Subject: id.String(), ID: uuid.NewString(),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}
	sign := func(method jwt.SigningMethod, key any, claims jwt.RegisteredClaims) string {
		t.Helper()
		s, err := jwt.NewWithClaims(method, claims).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	expired, noExpiry, badSubject, noSession, otherIssuer := valid, valid, valid, valid, valid
	expired.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Minute))
	noExpiry.ExpiresAt = nil
	badSubject.Subject = "not-a-uuid"
	noSession.ID = ""
	otherIssuer.Issuer = "someone-else"
	key := []byte(testSecret)

	tests := map[string]string{
		"empty":         "",
		"garbage":       "a.b.c",
		"expired":       sign(jwt.SigningMethodHS256, key, expired),
		"no expiry":     sign(jwt.SigningMethodHS256, key, noExpiry),
		"bad subject":   sign(jwt.SigningMethodHS256, key, badSubject),
		"no session id": sign(jwt.SigningMethodHS256, key, noSession),
		"other issuer":  sign(jwt.SigningMethodHS256, key, otherIssuer),
		"other secret":  sign(jwt.SigningMethodHS256, []byte("another-secret-another-secret-123"), valid),
		"alg none":      sign(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, valid),
		"alg not HS256": sign(jwt.SigningMethodHS512, key, valid),
	}
	for name, token := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := NewTokens(testSecret).Verify(token); !errors.Is(err, ErrInvalidToken) {
				t.Fatalf("Verify() error = %v, want ErrInvalidToken", err)
			}
		})
	}
}
