package persistence

import (
	"github.com/google/uuid"
	"time"
)

type Comment struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ThreadID  uuid.UUID `gorm:"type:uuid"`
	AuthorID  uuid.UUID `gorm:"type:uuid"`
	Body      string
	CreatedAt time.Time
	UpdatedAt time.Time
}
