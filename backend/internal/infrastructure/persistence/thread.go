package persistence

import (
	"time"

	"github.com/google/uuid"
)

type Thread struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	AuthorID      uuid.UUID `gorm:"type:uuid"`
	BookTitle     string
	BookAuthor    string
	Title         string
	Body          string
	TotalPages    int
	RequiredPages int
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
