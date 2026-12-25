package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const issuer = "rebuild-api"

var ErrInvalidToken = errors.New("invalid token")

// Claims is what a valid token says: whose it is and which session it belongs to.
type Claims struct {
	UserID    uuid.UUID
	SessionID uuid.UUID
}

// Tokens issues and verifies the JWTs kept in the session cookie. A valid
// signature alone does not log anyone in: Service also checks that the
// session still exists.
type Tokens struct {
	secret []byte
	now    func() time.Time
}

func NewTokens(secret string) *Tokens {
	return &Tokens{secret: []byte(secret), now: time.Now}
}

func (t *Tokens) Issue(c Claims, expiresAt time.Time) (string, error) {
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    issuer,
		Subject:   c.UserID.String(),
		ID:        c.SessionID.String(),
		IssuedAt:  jwt.NewNumericDate(t.now()),
		ExpiresAt: jwt.NewNumericDate(expiresAt),
	}).SignedString(t.secret)
}

func (t *Tokens) Verify(token string) (Claims, error) {
	var rc jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(token, &rc,
		func(*jwt.Token) (any, error) { return t.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(issuer),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(t.now),
	)
	if err != nil {
		return Claims{}, ErrInvalidToken
	}
	userID, err := uuid.Parse(rc.Subject)
	if err != nil {
		return Claims{}, ErrInvalidToken
	}
	sessionID, err := uuid.Parse(rc.ID)
	if err != nil {
		return Claims{}, ErrInvalidToken
	}
	return Claims{UserID: userID, SessionID: sessionID}, nil
}
