package application

import (
	"context"
	"net/url"
	"strings"
	"unicode/utf8"

	"pagemates/backend/internal/domain"
)

type ProfileRepository interface {
	FindByID(context.Context, string) (domain.User, error)
	UpdateProfile(context.Context, string, domain.ProfileChanges) (domain.User, error)
}

type Profile struct{ users ProfileRepository }

func NewProfile(users ProfileRepository) *Profile { return &Profile{users: users} }

func (s *Profile) Get(ctx context.Context, userID string) (domain.User, error) {
	return s.users.FindByID(ctx, userID)
}

func (s *Profile) Update(ctx context.Context, userID string, changes domain.ProfileChanges) (domain.User, error) {
	var fields []FieldViolation
	if changes.DisplayName == nil && changes.Bio == nil && !changes.AvatarSet {
		return domain.User{}, &ValidationError{Fields: []FieldViolation{{"", "Укажите хотя бы одно поле профиля."}}}
	}
	if changes.DisplayName != nil {
		name := strings.TrimSpace(*changes.DisplayName)
		changes.DisplayName = &name
		if n := utf8.RuneCountInString(name); n < 1 || n > 100 || strings.ContainsRune(name, 0) {
			fields = append(fields, FieldViolation{"display_name", "Имя должно содержать от 1 до 100 символов."})
		}
	}
	if changes.Bio != nil {
		bio := strings.TrimSpace(*changes.Bio)
		changes.Bio = &bio
		if utf8.RuneCountInString(bio) > 2000 || strings.ContainsRune(bio, 0) {
			fields = append(fields, FieldViolation{"bio", "Описание должно содержать не больше 2000 символов и не содержать нулевой символ."})
		}
	}
	if changes.AvatarSet && changes.AvatarURL != nil {
		value := *changes.AvatarURL
		u, err := url.ParseRequestURI(value)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || utf8.RuneCountInString(value) > 2048 {
			fields = append(fields, FieldViolation{"avatar_url", "Укажите HTTPS URL длиной до 2048 символов."})
		}
	}
	if len(fields) > 0 {
		return domain.User{}, &ValidationError{Fields: fields}
	}
	return s.users.UpdateProfile(ctx, userID, changes)
}
