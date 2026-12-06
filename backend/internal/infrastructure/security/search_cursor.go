package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math"
	"strings"

	"github.com/google/uuid"
	"pagemates/backend/internal/application"
	"pagemates/backend/internal/domain"
)

type SearchCursors struct{ key []byte }

func NewSearchCursors(secret string) *SearchCursors {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("pagemates/search-cursor/v1"))
	return &SearchCursors{key: mac.Sum(nil)}
}

func (c *SearchCursors) Encode(value application.SearchCursor) (string, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	payload := "v1." + base64.RawURLEncoding.EncodeToString(data)
	mac := hmac.New(sha256.New, c.key)
	mac.Write([]byte(payload))
	return payload + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}

func (c *SearchCursors) Decode(token string) (application.SearchCursor, error) {
	var value application.SearchCursor
	if len(token) < 1 || len(token) > 2048 {
		return value, domain.ErrInvalidCursor
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 || parts[0] != "v1" {
		return value, domain.ErrInvalidCursor
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return value, domain.ErrInvalidCursor
	}
	mac := hmac.New(sha256.New, c.key)
	mac.Write([]byte(parts[0] + "." + parts[1]))
	if !hmac.Equal(signature, mac.Sum(nil)) {
		return value, domain.ErrInvalidCursor
	}
	data, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || json.Unmarshal(data, &value) != nil {
		return value, domain.ErrInvalidCursor
	}
	if _, err := uuid.Parse(value.After.ID); err != nil || value.After.CreatedAt.IsZero() || math.IsNaN(value.After.Score) || math.IsInf(value.After.Score, 0) || value.After.Score < 0 || value.After.Score > 1 {
		return value, domain.ErrInvalidCursor
	}
	return value, nil
}
