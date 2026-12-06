//go:build integration

package httpserver_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/alexedwards/argon2id"
	"gorm.io/gorm"

	"pagemates/backend/internal/application"
	httpserver "pagemates/backend/internal/infrastructure/http"
	"pagemates/backend/internal/infrastructure/http/generated"
	"pagemates/backend/internal/infrastructure/http/handlers"
	"pagemates/backend/internal/infrastructure/persistence"
	"pagemates/backend/internal/infrastructure/security"
	"pagemates/backend/internal/testutil"
	"pagemates/backend/migrations"
)

func TestRegisterUser(t *testing.T) {
	server, db := newRegistrationServer(t)
	response, body := register(t, server, `{
		"login": "  Anna  ",
		"display_name": "  Анна  ",
		"password": " password123 ",
		"age": 18
	}`)
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", response.StatusCode, body)
	}
	if response.Header.Get("Location") != "/api/v1/me" {
		t.Fatal("missing profile location")
	}
	var profile generated.SelfProfile
	if err := json.Unmarshal(body, &profile); err != nil {
		t.Fatal(err)
	}
	if profile.Login != "anna" || profile.DisplayName != "Анна" || !profile.PremiumUntil.IsNull() {
		t.Fatalf("unexpected profile: %s", body)
	}
	if strings.Contains(string(body), "password") {
		t.Fatal("response contains password data")
	}
	var user persistence.User
	if err := db.First(&user, "id = ?", profile.Id).Error; err != nil {
		t.Fatal(err)
	}
	matched, err := argon2id.ComparePasswordAndHash(" password123 ", user.PasswordHash)
	if err != nil || !matched {
		t.Fatalf("stored hash does not match the password: %v", err)
	}
}

func TestRegisterInvalidRequest(t *testing.T) {
	server, db := newRegistrationServer(t)
	for _, tc := range []struct {
		name, body, code string
		status           int
	}{
		{"underage", `{"login":"anna","display_name":"Анна","password":"password123","age":17}`, "AGE_RESTRICTED", 422},
		{"missing password", `{"login":"anna","display_name":"Анна","age":18}`, "VALIDATION_FAILED", 422},
		{"wrong age type", `{"login":"anna","display_name":"Анна","password":"password123","age":"18"}`, "VALIDATION_FAILED", 422},
		{"unknown field", `{"login":"anna","display_name":"Анна","password":"password123","age":18,"premium":true}`, "VALIDATION_FAILED", 422},
		{"broken JSON", `{"login":`, "INVALID_JSON", 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response, body := register(t, server, tc.body)
			if response.StatusCode != tc.status {
				t.Fatalf("expected %d, got %d: %s", tc.status, response.StatusCode, body)
			}
			var apiError generated.Error
			if err := json.Unmarshal(body, &apiError); err != nil {
				t.Fatal(err)
			}
			if string(apiError.Code) != tc.code {
				t.Fatalf("expected %s, got %s", tc.code, apiError.Code)
			}
		})
	}
	var count int64
	if err := db.Model(&persistence.User{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("invalid requests created %d users", count)
	}
}

func TestRegisterSameLoginConcurrently(t *testing.T) {
	server, db := newRegistrationServer(t)
	type result struct {
		response *http.Response
		err      error
	}
	results := make(chan result, 2)
	for _, login := range []string{"Anna", " anna "} {
		go func() {
			body := `{"login":"` + login + `","display_name":"Анна","password":"password123","age":18}`
			response, err := server.Client().Post(server.URL+"/api/v1/auth/register", "application/json", strings.NewReader(body))
			results <- result{response, err}
		}()
	}
	statuses := make(map[int]int)
	for range 2 {
		r := <-results
		if r.err != nil {
			t.Fatal(r.err)
		}
		r.response.Body.Close()
		statuses[r.response.StatusCode]++
	}
	if statuses[http.StatusCreated] != 1 || statuses[http.StatusConflict] != 1 {
		t.Fatalf("expected one success and one conflict, got %v", statuses)
	}
	var count int64
	if err := db.Model(&persistence.User{}).Where("login = ?", "anna").Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("expected one user, got %d", count)
	}
}

func newRegistrationServer(t *testing.T) (*httptest.Server, *gorm.DB) {
	t.Helper()
	db := testutil.NewPostgres(t)
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	provider, err := migrations.NewProvider(pool)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.Up(t.Context()); err != nil {
		t.Fatal(err)
	}
	users := persistence.NewUserRepository(db)
	passwords := security.Argon2Hasher{}
	tokens, err := security.NewTokens(testAuthSecret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	access := application.NewGetThread(users, persistence.NewThreadRepository(db))
	api := handlers.NewAPI(
		application.NewRegisterUser(users, passwords),
		application.NewLoginUser(users, passwords, tokens),
		application.NewProfile(users),
		application.NewCreateThread(users, persistence.NewThreadRepository(db)),
		access,
		application.NewComments(access, users, persistence.NewCommentRepository(db), security.NewCommentCursors(testAuthSecret)),
		application.NewSearchThreads(users, persistence.NewThreadRepository(db), security.NewSearchCursors(testAuthSecret)),
	)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	server := httptest.NewServer(httpserver.NewHandler(api, tokens, logger))
	server.Client().Timeout = 10 * time.Second
	t.Cleanup(server.Close)
	return server, db
}

func register(t *testing.T, server *httptest.Server, body string) (*http.Response, []byte) {
	t.Helper()
	response, err := server.Client().Post(server.URL+"/api/v1/auth/register", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response, data
}
