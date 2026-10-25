package persistence

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"pagemates/backend/internal/domain"
)

type UserRepository struct{ db *gorm.DB }

func NewUserRepository(db *gorm.DB) *UserRepository { return &UserRepository{db: db} }

func (r *UserRepository) Create(ctx context.Context, user domain.User) (domain.User, error) {
	row := User{
		Login:        user.Login,
		PasswordHash: user.PasswordHash,
		DisplayName:  user.DisplayName,
	}
	if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" && pgErr.ConstraintName == "users_login_unique" {
				return domain.User{}, domain.ErrLoginTaken
			}
			return domain.User{}, fmt.Errorf("create user: PostgreSQL error %s", pgErr.Code)
		}
		return domain.User{}, fmt.Errorf("create user: %w", err)
	}
	return domain.User{
		ID:           row.ID.String(),
		Login:        row.Login,
		PasswordHash: row.PasswordHash,
		DisplayName:  row.DisplayName,
		AvatarURL:    row.AvatarURL,
		Bio:          row.Bio,
		PremiumUntil: row.PremiumUntil,
		CreatedAt:    row.CreatedAt.UTC(),
		UpdatedAt:    row.UpdatedAt.UTC(),
	}, nil
}
