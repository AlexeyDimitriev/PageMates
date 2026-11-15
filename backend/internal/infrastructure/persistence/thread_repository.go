package persistence

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"pagemates/backend/internal/domain"
)

type ThreadRepository struct{ db *gorm.DB }

func NewThreadRepository(db *gorm.DB) *ThreadRepository { return &ThreadRepository{db: db} }

func (r *ThreadRepository) Create(ctx context.Context, thread domain.Thread) (domain.Thread, error) {
	authorID, err := uuid.Parse(thread.Author.ID)
	if err != nil {
		return domain.Thread{}, fmt.Errorf("invalid thread author ID")
	}
	row := Thread{
		AuthorID: authorID, BookTitle: thread.BookTitle, BookAuthor: thread.BookAuthor,
		Title: thread.Title, Body: thread.Body,
		TotalPages: thread.TotalPages, RequiredPages: thread.RequiredPages,
	}
	if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23503" {
				return domain.Thread{}, domain.ErrUserNotFound
			}
			return domain.Thread{}, fmt.Errorf("create thread: PostgreSQL error %s", pgErr.Code)
		}
		return domain.Thread{}, fmt.Errorf("create thread: %w", err)
	}
	thread.ID = row.ID.String()
	thread.CreatedAt = row.CreatedAt.UTC()
	thread.UpdatedAt = row.UpdatedAt.UTC()
	return thread, nil
}

func (r *ThreadRepository) FindByID(ctx context.Context, id string) (domain.Thread, error) {
	var row struct {
		Thread
		DisplayName string
		AvatarURL   *string
	}
	err := r.db.WithContext(ctx).Table("threads").Select("threads.*, users.display_name, users.avatar_url").Joins("JOIN users ON users.id = threads.author_id").Where("threads.id = ?", id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Thread{}, domain.ErrThreadNotFound
	}
	if err != nil {
		return domain.Thread{}, fmt.Errorf("find thread: %w", err)
	}
	return domain.Thread{
		ID: row.ID.String(), Author: domain.ThreadAuthor{ID: row.AuthorID.String(), DisplayName: row.DisplayName, AvatarURL: row.AvatarURL},
		BookTitle: row.BookTitle, BookAuthor: row.BookAuthor, Title: row.Title, Body: row.Body,
		TotalPages: row.TotalPages, RequiredPages: row.RequiredPages,
		CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC(),
	}, nil
}
