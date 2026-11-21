package application

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"pagemates/backend/internal/domain"
)

type CommentRepository interface {
	Create(context.Context, domain.Comment) (domain.Comment, error)
	List(context.Context, string, *domain.CommentPosition, int) ([]domain.Comment, error)
}

type CommentQuery struct {
	UserID     string
	ThreadID   string
	Protection bool
	Progress   float64
	Limit      int
}

type CommentCursor struct {
	Query     CommentQuery
	After     domain.CommentPosition
	ExpiresAt time.Time
}

type CommentCursorCodec interface {
	Encode(CommentCursor) (string, error)
	Decode(string) (CommentCursor, error)
}

type CommentPage struct {
	Items      []domain.Comment
	NextCursor *string
}

type Comments struct {
	access   *GetThread
	users    ThreadAuthorRepository
	comments CommentRepository
	cursors  CommentCursorCodec
}

func NewComments(access *GetThread, users ThreadAuthorRepository, comments CommentRepository, cursors CommentCursorCodec) *Comments {
	return &Comments{access: access, users: users, comments: comments, cursors: cursors}
}

func (s *Comments) Create(ctx context.Context, query CommentQuery, body string) (domain.Comment, error) {
	if _, err := s.access.Execute(ctx, query.UserID, query.ThreadID, query.Protection, query.Progress); err != nil {
		return domain.Comment{}, err
	}
	body = strings.TrimSpace(body)
	if !utf8.ValidString(body) || utf8.RuneCountInString(body) < 1 || utf8.RuneCountInString(body) > 10000 || strings.ContainsRune(body, 0) {
		return domain.Comment{}, &ValidationError{Fields: []FieldViolation{{Field: "body", Message: "Комментарий должен содержать от 1 до 10000 символов без нулевого символа."}}}
	}
	author, err := s.users.FindByID(ctx, query.UserID)
	if err != nil {
		return domain.Comment{}, err
	}
	return s.comments.Create(ctx, domain.Comment{ThreadID: query.ThreadID, Author: domain.ThreadAuthor{ID: author.ID, DisplayName: author.DisplayName, AvatarURL: author.AvatarURL}, Body: body})
}

func (s *Comments) List(ctx context.Context, query CommentQuery, cursor *string) (CommentPage, error) {
	if _, err := s.access.Execute(ctx, query.UserID, query.ThreadID, query.Protection, query.Progress); err != nil {
		return CommentPage{}, err
	}
	if query.Limit < 1 || query.Limit > 100 {
		return CommentPage{}, &ValidationError{Fields: []FieldViolation{{Field: "limit", Message: "Укажите размер страницы от 1 до 100."}}}
	}
	var after *domain.CommentPosition
	expiresAt := time.Now().Add(24 * time.Hour)
	if cursor != nil {
		value, err := s.cursors.Decode(*cursor)
		if err != nil {
			return CommentPage{}, err
		}
		if value.Query != query || !value.ExpiresAt.After(time.Now()) {
			return CommentPage{}, domain.ErrInvalidCursor
		}
		after = &value.After
		expiresAt = value.ExpiresAt
	}
	items, err := s.comments.List(ctx, query.ThreadID, after, query.Limit+1)
	if err != nil {
		return CommentPage{}, err
	}
	page := CommentPage{Items: items}
	if len(items) > query.Limit {
		page.Items = items[:query.Limit]
		last := page.Items[len(page.Items)-1]
		next, err := s.cursors.Encode(CommentCursor{Query: query, After: domain.CommentPosition{ID: last.ID, CreatedAt: last.CreatedAt}, ExpiresAt: expiresAt})
		if err != nil {
			return CommentPage{}, err
		}
		page.NextCursor = &next
	}
	return page, nil
}
