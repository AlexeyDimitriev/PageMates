package application

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"pagemates/backend/internal/domain"
)

type UserRepository interface {
	Create(context.Context, domain.User) (domain.User, error)
}

type PasswordHasher interface {
	Hash(string) (string, error)
}

type FieldViolation struct {
	Field   string
	Message string
}

type ValidationError struct {
	Fields []FieldViolation
}

func (e *ValidationError) Error() string { return "invalid registration data" }

type RegisterInput struct {
	Login       string
	Password    string
	DisplayName string
	Age         int
}

type RegisterUser struct {
	users     UserRepository
	passwords PasswordHasher
}

func NewRegisterUser(users UserRepository, passwords PasswordHasher) *RegisterUser {
	return &RegisterUser{users: users, passwords: passwords}
}

func (s *RegisterUser) Execute(ctx context.Context, input RegisterInput) (domain.User, error) {
	input.Login = strings.ToLower(strings.TrimSpace(input.Login))
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	var fields []FieldViolation
	for _, value := range []struct {
		field, text string
		min, max    int
	}{
		{"login", input.Login, 3, 64},
		{"password", input.Password, 8, 128},
		{"display_name", input.DisplayName, 1, 100},
	} {
		length := utf8.RuneCountInString(value.text)
		if !utf8.ValidString(value.text) || length < value.min || length > value.max {
			fields = append(fields, FieldViolation{value.field, fmt.Sprintf("Длина должна быть от %d до %d символов.", value.min, value.max)})
		} else if value.field != "password" && strings.ContainsRune(value.text, 0) {
			fields = append(fields, FieldViolation{value.field, "Нулевой символ недопустим."})
		}
	}
	if len(fields) > 0 {
		return domain.User{}, &ValidationError{Fields: fields}
	}
	if input.Age < 18 {
		return domain.User{}, domain.ErrAgeRestricted
	}
	if err := ctx.Err(); err != nil {
		return domain.User{}, err
	}
	hash, err := s.passwords.Hash(input.Password)
	if err != nil {
		return domain.User{}, fmt.Errorf("hash password: %w", err)
	}
	return s.users.Create(ctx, domain.User{
		Login:        input.Login,
		PasswordHash: hash,
		DisplayName:  input.DisplayName,
	})
}
