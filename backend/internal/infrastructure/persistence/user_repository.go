package persistence

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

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
	return userDomain(row), nil
}

func (r *UserRepository) FindByLogin(ctx context.Context, login string) (domain.User, error) {
	var row User
	if err := r.db.WithContext(ctx).Where("login = ?", login).First(&row).Error; err != nil {
		return domain.User{}, userDatabaseError(err)
	}
	return userDomain(row), nil
}

func (r *UserRepository) FindByID(ctx context.Context, id string) (domain.User, error) {
	var row User
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&row).Error; err != nil {
		return domain.User{}, userDatabaseError(err)
	}
	return userDomain(row), nil
}

func (r *UserRepository) UpdateProfile(ctx context.Context, id string, changes domain.ProfileChanges) (domain.User, error) {
	updates := make(map[string]any)
	if changes.DisplayName != nil {
		updates["display_name"] = *changes.DisplayName
	}
	if changes.Bio != nil {
		updates["bio"] = *changes.Bio
	}
	if changes.AvatarSet {
		updates["avatar_url"] = nil
		if changes.AvatarURL != nil {
			updates["avatar_url"] = *changes.AvatarURL
		}
	}
	var row User
	result := r.db.WithContext(ctx).Model(&row).Where("id = ?", id).Clauses(clause.Returning{}).Updates(updates)
	if result.Error != nil {
		return domain.User{}, userDatabaseError(result.Error)
	}
	if result.RowsAffected == 0 {
		return domain.User{}, domain.ErrUserNotFound
	}
	return userDomain(row), nil
}

func userDatabaseError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.ErrUserNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return fmt.Errorf("user query: PostgreSQL error %s", pgErr.Code)
	}
	return fmt.Errorf("user query: %w", err)
}

func userDomain(row User) domain.User {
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
	}
}
