package persistence

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Login        string
	PasswordHash string
	DisplayName  string
	AvatarURL    *string
	Bio          string
	PremiumUntil *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
