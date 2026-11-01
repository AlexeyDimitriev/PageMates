//go:build integration

package httpserver_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"pagemates/backend/internal/infrastructure/http/generated"
	"pagemates/backend/internal/infrastructure/persistence"
)

const testAuthSecret = "0123456789abcdef0123456789abcdef"

func TestLogin(t *testing.T) {
	server, _ := newRegistrationServer(t)
	createAccount(t, server, "anna")
	session := loginAccount(t, server, " ANNA ")
	if session.TokenType != "Bearer" || session.ExpiresIn != 3600 || session.AccessToken == "" {
		t.Fatalf("unexpected session: type=%s lifetime=%d", session.TokenType, session.ExpiresIn)
	}
	response, body := requestJSON(t, server, "GET", "/api/v1/me", session.AccessToken, "")
	if response.StatusCode != 200 {
		t.Fatalf("get profile: %d %s", response.StatusCode, body)
	}
	var profile generated.SelfProfile
	if err := json.Unmarshal(body, &profile); err != nil {
		t.Fatal(err)
	}
	if profile.Login != "anna" || !profile.PremiumUntil.IsNull() {
		t.Fatalf("unexpected profile: %s", body)
	}
	for _, input := range []string{
		`{"login":"anna","password":"wrong-password"}`,
		`{"login":"unknown","password":"password123"}`,
	} {
		response, body := requestJSON(t, server, "POST", "/api/v1/auth/login", "", input)
		if response.StatusCode != 401 {
			t.Fatalf("bad credentials: %d %s", response.StatusCode, body)
		}
		var apiError generated.Error
		if err := json.Unmarshal(body, &apiError); err != nil {
			t.Fatal(err)
		}
		if apiError.Code != generated.INVALIDCREDENTIALS {
			t.Fatalf("unexpected error: %s", body)
		}
	}
}

func TestProtectedProfile(t *testing.T) {
	server, db := newRegistrationServer(t)
	createAccount(t, server, "anna")
	session := loginAccount(t, server, "anna")
	var user persistence.User
	if err := db.First(&user, "login = ?", "anna").Error; err != nil {
		t.Fatal(err)
	}
	claims := jwt.RegisteredClaims{Subject: user.ID.String(), Issuer: "pagemates", Audience: jwt.ClaimStrings{"pagemates-api"}, ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour))}
	expired, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(testAuthSecret))
	if err != nil {
		t.Fatal(err)
	}
	for _, token := range []string{"", "invalid-token", expired} {
		for _, method := range []string{"GET", "PATCH"} {
			response, body := requestJSON(t, server, method, "/api/v1/me", token, `{"bio":"hello"}`)
			if response.StatusCode != 401 || response.Header.Get("WWW-Authenticate") != "Bearer" {
				t.Fatalf("expected authorization failure: %d %s", response.StatusCode, body)
			}
		}
	}
	if err := db.Delete(&user).Error; err != nil {
		t.Fatal(err)
	}
	response, body := requestJSON(t, server, "GET", "/api/v1/me", session.AccessToken, "")
	if response.StatusCode != 401 {
		t.Fatalf("deleted account still authorized: %d %s", response.StatusCode, body)
	}
}

func createAccount(t *testing.T, server *httptest.Server, login string) {
	t.Helper()
	response, body := register(t, server, fmt.Sprintf(`{"login":%q,"display_name":"Reader","password":"password123","age":18}`, login))
	if response.StatusCode != 201 {
		t.Fatalf("create account: %d %s", response.StatusCode, body)
	}
}

func loginAccount(t *testing.T, server *httptest.Server, login string) generated.AuthSession {
	t.Helper()
	response, body := requestJSON(t, server, "POST", "/api/v1/auth/login", "", fmt.Sprintf(`{"login":%q,"password":"password123"}`, login))
	if response.StatusCode != 200 {
		t.Fatalf("login: %d %s", response.StatusCode, body)
	}
	var session generated.AuthSession
	if err := json.Unmarshal(body, &session); err != nil {
		t.Fatal(err)
	}
	return session
}

func requestJSON(t *testing.T, server *httptest.Server, method, path, token, body string) (*http.Response, []byte) {
	t.Helper()
	request, err := http.NewRequest(method, server.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := server.Client().Do(request)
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
