package application_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"pagemates/backend/internal/application"
	"pagemates/backend/internal/domain"
)

type userStore struct {
	created []domain.User
	err     error
}

func (s *userStore) Create(_ context.Context, user domain.User) (domain.User, error) {
	if s.err != nil {
		return domain.User{}, s.err
	}
	s.created = append(s.created, user)
	return user, nil
}

type passwordHasher struct {
	passwords []string
	err       error
}

func (h *passwordHasher) Hash(password string) (string, error) {
	h.passwords = append(h.passwords, password)
	return "test-hash", h.err
}

func TestRegisterNormalizesProfileAndPreservesPassword(t *testing.T) {
	store, hasher := &userStore{}, &passwordHasher{}
	register := application.NewRegisterUser(store, hasher)
	password := " " + strings.Repeat("я", 126) + " "
	user, err := register.Execute(context.Background(), application.RegisterInput{
		Login: "  ЧИТАТЕЛЬ  ", DisplayName: "  Анна  ", Password: password, Age: 18,
	})
	if err != nil {
		t.Fatal(err)
	}
	if user.Login != "читатель" || user.DisplayName != "Анна" {
		t.Fatalf("profile not normalized: %+v", user)
	}
	if len(hasher.passwords) != 1 || hasher.passwords[0] != password {
		t.Fatal("password was changed before hashing")
	}
	if len(store.created) != 1 || store.created[0].PasswordHash != "test-hash" || user.PremiumUntil != nil {
		t.Fatal("unexpected registration result")
	}
}

func TestRegisterRejectsInvalidInputBeforeHashing(t *testing.T) {
	for _, tc := range []struct {
		name     string
		change   func(*application.RegisterInput)
		ageError bool
	}{
		{"underage", func(i *application.RegisterInput) { i.Age = 17 }, true},
		{"negative age", func(i *application.RegisterInput) { i.Age = -1 }, true},
		{"short login", func(i *application.RegisterInput) { i.Login = " ab " }, false},
		{"long login", func(i *application.RegisterInput) { i.Login = strings.Repeat("я", 65) }, false},
		{"blank name", func(i *application.RegisterInput) { i.DisplayName = " \t\n " }, false},
		{"long name", func(i *application.RegisterInput) { i.DisplayName = strings.Repeat("я", 101) }, false},
		{"short password", func(i *application.RegisterInput) { i.Password = "1234567" }, false},
		{"long password", func(i *application.RegisterInput) { i.Password = strings.Repeat("я", 129) }, false},
		{"null byte in login", func(i *application.RegisterInput) { i.Login = "abc\x00def" }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store, hasher := &userStore{}, &passwordHasher{}
			input := application.RegisterInput{Login: "reader", DisplayName: "Reader", Password: "password123", Age: 18}
			tc.change(&input)
			_, err := application.NewRegisterUser(store, hasher).Execute(context.Background(), input)
			if tc.ageError {
				if !errors.Is(err, domain.ErrAgeRestricted) {
					t.Fatalf("expected age restriction, got %v", err)
				}
			} else {
				var invalid *application.ValidationError
				if !errors.As(err, &invalid) || len(invalid.Fields) == 0 {
					t.Fatalf("expected field errors, got %v", err)
				}
			}
			if len(store.created) != 0 || len(hasher.passwords) != 0 {
				t.Fatal("invalid input reached hashing or persistence")
			}
		})
	}
}

func TestRegisterPropagatesFailures(t *testing.T) {
	failure := errors.New("hash unavailable")
	input := application.RegisterInput{Login: "reader", DisplayName: "Reader", Password: "password123", Age: 18}
	store := &userStore{}
	_, err := application.NewRegisterUser(store, &passwordHasher{err: failure}).Execute(context.Background(), input)
	if !errors.Is(err, failure) || len(store.created) != 0 {
		t.Fatalf("hash failure not propagated: %v", err)
	}
	_, err = application.NewRegisterUser(&userStore{err: domain.ErrLoginTaken}, &passwordHasher{}).Execute(context.Background(), input)
	if !errors.Is(err, domain.ErrLoginTaken) {
		t.Fatalf("duplicate login not propagated: %v", err)
	}
}
