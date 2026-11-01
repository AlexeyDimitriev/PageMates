package security

import (
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"pagemates/backend/internal/domain"
)

func TestTokenRoundTrip(t *testing.T) {
	tokens, err := NewTokens("0123456789abcdef0123456789abcdef", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	userID := uuid.NewString()
	session, err := tokens.Issue(userID)
	if err != nil {
		t.Fatal(err)
	}
	if session.ExpiresIn != 3600 {
		t.Fatalf("unexpected lifetime: %d", session.ExpiresIn)
	}
	id, err := tokens.Verify(session.AccessToken)
	if err != nil || id != userID {
		t.Fatalf("token verification: id=%s error=%v", id, err)
	}
}

func TestRejectInvalidToken(t *testing.T) {
	secret := "0123456789abcdef0123456789abcdef"
	tokens, err := NewTokens(secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		change func(*jwt.RegisteredClaims)
		method jwt.SigningMethod
		key    string
	}{
		{"expired", func(c *jwt.RegisteredClaims) { c.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Hour)) }, jwt.SigningMethodHS256, secret},
		{"missing expiry", func(c *jwt.RegisteredClaims) { c.ExpiresAt = nil }, jwt.SigningMethodHS256, secret},
		{"wrong issuer", func(c *jwt.RegisteredClaims) { c.Issuer = "another-app" }, jwt.SigningMethodHS256, secret},
		{"wrong audience", func(c *jwt.RegisteredClaims) { c.Audience = jwt.ClaimStrings{"another-app"} }, jwt.SigningMethodHS256, secret},
		{"invalid subject", func(c *jwt.RegisteredClaims) { c.Subject = "not-a-uuid" }, jwt.SigningMethodHS256, secret},
		{"future issue time", func(c *jwt.RegisteredClaims) { c.IssuedAt = jwt.NewNumericDate(time.Now().Add(time.Hour)) }, jwt.SigningMethodHS256, secret},
		{"wrong algorithm", func(*jwt.RegisteredClaims) {}, jwt.SigningMethodHS384, secret},
		{"wrong signature", func(*jwt.RegisteredClaims) {}, jwt.SigningMethodHS256, "another-secret-at-least-32-bytes-long"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			claims := jwt.RegisteredClaims{Subject: uuid.NewString(), Issuer: "pagemates", Audience: jwt.ClaimStrings{"pagemates-api"}, ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}
			tc.change(&claims)
			encoded, err := jwt.NewWithClaims(tc.method, claims).SignedString([]byte(tc.key))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := tokens.Verify(encoded); !errors.Is(err, domain.ErrUnauthorized) {
				t.Fatalf("expected unauthorized, got %v", err)
			}
		})
	}
}
