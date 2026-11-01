package application

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"pagemates/backend/internal/domain"
)

type LoginUserRepository interface {
	FindByLogin(context.Context, string) (domain.User, error)
}

type PasswordVerifier interface {
	Verify(password, hash string) (bool, error)
}

type Session struct {
	AccessToken string
	ExpiresIn   int
}

type TokenIssuer interface {
	Issue(userID string) (Session, error)
}

type TokenVerifier interface {
	Verify(token string) (string, error)
}

type LoginUser struct {
	users     LoginUserRepository
	passwords PasswordVerifier
	tokens    TokenIssuer
}

func NewLoginUser(users LoginUserRepository, passwords PasswordVerifier, tokens TokenIssuer) *LoginUser {
	return &LoginUser{users: users, passwords: passwords, tokens: tokens}
}

func (s *LoginUser) Execute(ctx context.Context, login, password string) (Session, error) {
	login = strings.ToLower(strings.TrimSpace(login))
	var fields []FieldViolation
	if n := utf8.RuneCountInString(login); n < 3 || n > 64 || strings.ContainsRune(login, 0) {
		fields = append(fields, FieldViolation{"login", "Длина логина должна быть от 3 до 64 символов."})
	}
	if n := utf8.RuneCountInString(password); n < 1 || n > 128 {
		fields = append(fields, FieldViolation{"password", "Длина пароля должна быть от 1 до 128 символов."})
	}
	if len(fields) > 0 {
		return Session{}, &ValidationError{Fields: fields}
	}
	user, err := s.users.FindByLogin(ctx, login)
	missing := errors.Is(err, domain.ErrUserNotFound)
	if err != nil && !missing {
		return Session{}, err
	}
	matched, err := s.passwords.Verify(password, user.PasswordHash)
	if err != nil {
		return Session{}, err
	}
	if missing || !matched {
		return Session{}, domain.ErrInvalidCredentials
	}
	return s.tokens.Issue(user.ID)
}
