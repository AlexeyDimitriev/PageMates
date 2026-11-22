package domain

import "time"

type Comment struct {
	ID        string
	ThreadID  string
	Author    ThreadAuthor
	Body      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type CommentPosition struct {
	CreatedAt time.Time
	ID        string
}
