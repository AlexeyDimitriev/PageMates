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

type CommentRepository struct{ db *gorm.DB }

func NewCommentRepository(db *gorm.DB) *CommentRepository { return &CommentRepository{db: db} }

func (r *CommentRepository) Create(ctx context.Context, comment domain.Comment) (domain.Comment, error) {
	authorID, err := uuid.Parse(comment.Author.ID)
	if err != nil {
		return domain.Comment{}, fmt.Errorf("invalid comment author ID")
	}
	threadID, err := uuid.Parse(comment.ThreadID)
	if err != nil {
		return domain.Comment{}, fmt.Errorf("invalid comment thread ID")
	}
	row := Comment{AuthorID: authorID, ThreadID: threadID, Body: comment.Body}
	if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23503" {
				if pgErr.ConstraintName == "comments_author_id_fkey" {
					return domain.Comment{}, domain.ErrUserNotFound
				}
				if pgErr.ConstraintName == "comments_thread_id_fkey" {
					return domain.Comment{}, domain.ErrThreadNotFound
				}
			}
			return domain.Comment{}, fmt.Errorf("create comment: PostgreSQL error %s", pgErr.Code)
		}
		return domain.Comment{}, fmt.Errorf("create comment: %w", err)
	}
	comment.ID = row.ID.String()
	comment.CreatedAt = row.CreatedAt.UTC()
	comment.UpdatedAt = row.UpdatedAt.UTC()
	return comment, nil
}

func (r *CommentRepository) List(ctx context.Context, threadID string, after *domain.CommentPosition, limit int) ([]domain.Comment, error) {
	var rows []struct {
		Comment
		DisplayName string
		AvatarURL   *string
	}
	query := r.db.WithContext(ctx).Table("comments").Select("comments.*, users.display_name, users.avatar_url").Joins("JOIN users ON users.id = comments.author_id").Where("comments.thread_id = ?", threadID)
	if after != nil {
		query = query.Where("(comments.created_at, comments.id) > (?, ?)", after.CreatedAt, after.ID)
	}
	if err := query.Order("comments.created_at ASC, comments.id ASC").Limit(limit).Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("list comments: %w", err)
	}
	result := make([]domain.Comment, 0, len(rows))
	for _, row := range rows {
		result = append(result, domain.Comment{ID: row.ID.String(), ThreadID: row.ThreadID.String(), Author: domain.ThreadAuthor{ID: row.AuthorID.String(), DisplayName: row.DisplayName, AvatarURL: row.AvatarURL}, Body: row.Body, CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC()})
	}
	return result, nil
}
