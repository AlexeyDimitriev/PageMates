package domain

import (
	"testing"
	"time"
)

func TestHasPremium(t *testing.T) {
	now := time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC)
	if (User{}).HasPremium(now) {
		t.Fatal("user without subscription has Premium")
	}
	for _, offset := range []time.Duration{-time.Second, 0, time.Second} {
		until := now.Add(offset)
		if got := (User{PremiumUntil: &until}).HasPremium(now); got != (offset > 0) {
			t.Errorf("expiry offset %s: got %v", offset, got)
		}
	}
}
