package application

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"pagemates/backend/internal/domain"
)

type ThreadAuthorRepository interface {
	FindByID(context.Context, string) (domain.User, error)
}

type ThreadCreator interface {
	Create(context.Context, domain.Thread) (domain.Thread, error)
}

type CreateThreadInput struct {
	BookTitle     string
	BookAuthor    string
	Title         string
	Body          string
	TotalPages    int
	RequiredPages int
}

type CreateThread struct {
	users   ThreadAuthorRepository
	threads ThreadCreator
}

func NewCreateThread(users ThreadAuthorRepository, threads ThreadCreator) *CreateThread {
	return &CreateThread{users: users, threads: threads}
}

func (s *CreateThread) Execute(ctx context.Context, authorID string, input CreateThreadInput) (domain.Thread, error) {
	author, err := s.users.FindByID(ctx, authorID)
	if err != nil {
		return domain.Thread{}, err
	}
	if !author.HasPremium(time.Now()) {
		return domain.Thread{}, domain.ErrPremiumRequired
	}
	input.BookTitle = strings.TrimSpace(input.BookTitle)
	input.BookAuthor = strings.TrimSpace(input.BookAuthor)
	input.Title = strings.TrimSpace(input.Title)
	input.Body = strings.TrimSpace(input.Body)
	var fields []FieldViolation
	for _, value := range []struct {
		field, text string
		max         int
	}{
		{"book_title", input.BookTitle, 300},
		{"book_author", input.BookAuthor, 300},
		{"title", input.Title, 200},
		{"body", input.Body, 10000},
	} {
		length := utf8.RuneCountInString(value.text)
		if !utf8.ValidString(value.text) || length < 1 || length > value.max || strings.ContainsRune(value.text, 0) {
			fields = append(fields, FieldViolation{value.field, fmt.Sprintf("Поле должно содержать от 1 до %d символов без нулевого символа.", value.max)})
		}
	}
	if input.TotalPages < 1 || input.TotalPages > 2147483647 {
		fields = append(fields, FieldViolation{"total_pages", "Укажите от 1 до 2147483647 страниц."})
	}
	if input.RequiredPages < 0 || input.RequiredPages > input.TotalPages || input.RequiredPages > 2147483647 {
		fields = append(fields, FieldViolation{"required_pages", "Количество страниц должно быть от 0 до общего количества."})
	}
	if len(fields) > 0 {
		return domain.Thread{}, &ValidationError{Fields: fields}
	}
	return s.threads.Create(ctx, domain.Thread{
		Author:    domain.ThreadAuthor{ID: author.ID, DisplayName: author.DisplayName, AvatarURL: author.AvatarURL},
		BookTitle: input.BookTitle, BookAuthor: input.BookAuthor,
		Title: input.Title, Body: input.Body,
		TotalPages: input.TotalPages, RequiredPages: input.RequiredPages,
	})
}
