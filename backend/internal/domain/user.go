package domain

import "time"

type User struct {
	ID           string
	Login        string
	PasswordHash string
	DisplayName  string
	AvatarURL    *string
	Bio          string
	PremiumUntil *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type ProfileChanges struct {
	DisplayName *string
	Bio         *string
	AvatarURL   *string
	AvatarSet   bool
}

func (u User) HasPremium(at time.Time) bool {
	return u.PremiumUntil != nil && u.PremiumUntil.After(at)
}
