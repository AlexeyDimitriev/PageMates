package persistence

import (
	"context"
	"encoding/json"
	"fmt"

	"pagemates/backend/internal/application"
	"pagemates/backend/internal/domain"
)

func (r *ThreadRepository) Search(ctx context.Context, query application.ThreadSearchQuery, after *application.ThreadSearchPosition) ([]application.ThreadSearchItem, error) {
	contexts, err := json.Marshal(query.Contexts)
	if err != nil {
		return nil, err
	}
	title := ""
	if query.BookTitle != nil {
		title = *query.BookTitle
	}
	sql := `WITH eligible AS (
 SELECT t.id, t.author_id, t.book_title, t.book_author, t.title,
 t.total_pages, t.required_pages, t.created_at, t.updated_at,
 u.display_name, u.avatar_url,
 CASE WHEN ? = '' THEN 0::double precision ELSE public.similarity(lower(t.book_title), ?)::double precision END AS score
 FROM threads t JOIN users u ON u.id = t.author_id
 LEFT JOIN jsonb_to_recordset(?::jsonb) AS progress(title text, author text, progress double precision)
 ON lower(t.book_title) = progress.title AND lower(t.book_author) = progress.author
 WHERE (NOT ? OR coalesce(progress.progress, 0) = 100
 OR t.required_pages::double precision * 100 <= greatest(0, coalesce(progress.progress, 0) - 5) * t.total_pages::double precision)`
	args := []any{title, title, string(contexts), query.Protection}
	if query.BookAuthor != nil {
		sql += " AND lower(t.book_author) = ?"
		args = append(args, *query.BookAuthor)
	}
	if query.AuthorID != nil {
		sql += " AND t.author_id = ?"
		args = append(args, *query.AuthorID)
	}
	sql += `), candidates AS (SELECT * FROM eligible WHERE `
	if title == "" {
		sql += "TRUE"
	} else {
		sql += `CASE WHEN EXISTS (SELECT 1 FROM eligible WHERE lower(book_title) = ?)
 THEN lower(book_title) = ? ELSE score >= 0.3 END`
		args = append(args, title, title)
	}
	sql += `) SELECT * FROM candidates`
	if after != nil {
		sql += " WHERE (score, created_at, id) < (?, ?, ?::uuid)"
		args = append(args, after.Score, after.CreatedAt, after.ID)
	}
	sql += " ORDER BY score DESC, created_at DESC, id DESC LIMIT ?"
	args = append(args, query.Limit+1)
	var rows []struct {
		Thread
		DisplayName string
		AvatarURL   *string
		Score       float64
	}
	if err := r.db.WithContext(ctx).Raw(sql, args...).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("search threads: %w", err)
	}
	result := make([]application.ThreadSearchItem, 0, len(rows))
	for _, row := range rows {
		result = append(result, application.ThreadSearchItem{
			Thread:   domain.Thread{ID: row.ID.String(), Author: domain.ThreadAuthor{ID: row.AuthorID.String(), DisplayName: row.DisplayName, AvatarURL: row.AvatarURL}, BookTitle: row.BookTitle, BookAuthor: row.BookAuthor, Title: row.Title, TotalPages: row.TotalPages, RequiredPages: row.RequiredPages, CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC()},
			Position: application.ThreadSearchPosition{ID: row.ID.String(), CreatedAt: row.CreatedAt.UTC(), Score: row.Score},
		})
	}
	return result, nil
}
