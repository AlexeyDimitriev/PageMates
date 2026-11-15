package domain

import "time"

type ThreadAuthor struct {
	ID          string
	DisplayName string
	AvatarURL   *string
}

type Thread struct {
	ID            string
	Author        ThreadAuthor
	BookTitle     string
	BookAuthor    string
	Title         string
	Body          string
	TotalPages    int
	RequiredPages int
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (t Thread) SpoilerLevel() float64 {
	return float64(t.RequiredPages) * 100 / float64(t.TotalPages)
}
