package security

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"pagemates/backend/internal/application"
	"pagemates/backend/internal/domain"
)

type Tokens struct {
	key []byte
	ttl time.Duration
}

func NewTokens(secret string, ttl time.Duration) (*Tokens, error) {
	if len(secret) < 32 {
		return nil, fmt.Errorf("AUTH_SECRET must contain at least 32 bytes")
	}
	if ttl < time.Second || ttl%time.Second != 0 {
		return nil, fmt.Errorf("AUTH_TOKEN_TTL must be a positive whole number of seconds")
	}
	return &Tokens{key: []byte(secret), ttl: ttl}, nil
}

func (s *Tokens) Issue(userID string) (application.Session, error) {
	now := time.Now().UTC()
	claims := jwt.RegisteredClaims{
		Subject:   userID,
		Issuer:    "pagemates",
		Audience:  jwt.ClaimStrings{"pagemates-api"},
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(s.ttl)),
		ID:        uuid.NewString(),
	}
	encoded, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.key)
	if err != nil {
		return application.Session{}, err
	}
	return application.Session{AccessToken: encoded, ExpiresIn: int(s.ttl / time.Second)}, nil
}

func (s *Tokens) Verify(encoded string) (string, error) {
	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(encoded, claims, func(_ *jwt.Token) (any, error) {
		return s.key, nil
	}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer("pagemates"),
		jwt.WithAudience("pagemates-api"), jwt.WithExpirationRequired(), jwt.WithIssuedAt())
	if err != nil || !token.Valid {
		return "", domain.ErrUnauthorized
	}
	id, err := uuid.Parse(claims.Subject)
	if err != nil || id == uuid.Nil {
		return "", domain.ErrUnauthorized
	}
	return id.String(), nil
}
