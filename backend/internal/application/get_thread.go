package application

import (
	"context"
	"math"

	"pagemates/backend/internal/domain"
)

type ThreadReader interface {
	FindByID(context.Context, string) (domain.Thread, error)
}

type GetThread struct {
	users   ThreadAuthorRepository
	threads ThreadReader
}

func NewGetThread(users ThreadAuthorRepository, threads ThreadReader) *GetThread {
	return &GetThread{users: users, threads: threads}
}

func (s *GetThread) Execute(ctx context.Context, userID, threadID string, protection bool, progress float64) (domain.Thread, error) {
	if _, err := s.users.FindByID(ctx, userID); err != nil {
		return domain.Thread{}, err
	}
	if math.IsNaN(progress) || math.IsInf(progress, 0) || progress < 0 || progress > 100 {
		return domain.Thread{}, &ValidationError{Fields: []FieldViolation{{Field: "reading_progress", Message: "Укажите прогресс от 0 до 100."}}}
	}
	thread, err := s.threads.FindByID(ctx, threadID)
	if err != nil {
		return domain.Thread{}, err
	}
	if protection && !thread.CanRead(progress) {
		return domain.Thread{}, domain.ErrSpoilerBlocked
	}
	return thread, nil
}
