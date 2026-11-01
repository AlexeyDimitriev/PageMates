//go:build integration

package httpserver_test

import (
	"encoding/json"
	"testing"

	"pagemates/backend/internal/infrastructure/http/generated"
	"pagemates/backend/internal/infrastructure/persistence"
)

func TestUpdateOwnProfile(t *testing.T) {
	server, db := newRegistrationServer(t)
	createAccount(t, server, "anna")
	createAccount(t, server, "boris")
	anna := loginAccount(t, server, "anna")
	boris := loginAccount(t, server, "boris")

	response, body := requestJSON(t, server, "PATCH", "/api/v1/me", anna.AccessToken,
		`{"display_name":" Анна ","bio":" Люблю читать ","avatar_url":"https://example.com/avatar.png"}`)
	if response.StatusCode != 200 {
		t.Fatalf("update profile: %d %s", response.StatusCode, body)
	}
	var profile generated.SelfProfile
	if err := json.Unmarshal(body, &profile); err != nil {
		t.Fatal(err)
	}
	if profile.Login != "anna" || profile.DisplayName != "Анна" || profile.Bio != "Люблю читать" {
		t.Fatalf("unexpected updated profile: %s", body)
	}
	avatar, err := profile.AvatarUrl.Get()
	if err != nil || avatar != "https://example.com/avatar.png" {
		t.Fatalf("avatar not saved: %s", body)
	}

	response, body = requestJSON(t, server, "PATCH", "/api/v1/me", anna.AccessToken, `{"bio":""}`)
	if response.StatusCode != 200 {
		t.Fatalf("clear bio: %d %s", response.StatusCode, body)
	}
	if err := json.Unmarshal(body, &profile); err != nil {
		t.Fatal(err)
	}
	avatar, err = profile.AvatarUrl.Get()
	if err != nil || avatar != "https://example.com/avatar.png" || profile.Bio != "" || profile.DisplayName != "Анна" {
		t.Fatalf("partial update changed omitted fields: %s", body)
	}
	response, body = requestJSON(t, server, "PATCH", "/api/v1/me", anna.AccessToken, `{"avatar_url":null}`)
	if response.StatusCode != 200 {
		t.Fatalf("clear avatar: %d %s", response.StatusCode, body)
	}
	if err := json.Unmarshal(body, &profile); err != nil {
		t.Fatal(err)
	}
	if !profile.AvatarUrl.IsNull() {
		t.Fatal("avatar was not cleared")
	}
	var stored persistence.User
	if err := db.First(&stored, "login = ?", "anna").Error; err != nil {
		t.Fatal(err)
	}
	if stored.AvatarURL != nil || stored.Bio != "" || stored.DisplayName != "Анна" {
		t.Fatal("profile changes were not persisted")
	}

	response, body = requestJSON(t, server, "GET", "/api/v1/me?user_id="+stored.ID.String(), boris.AccessToken, "")
	if response.StatusCode != 200 {
		t.Fatalf("get second profile: %d %s", response.StatusCode, body)
	}
	if err := json.Unmarshal(body, &profile); err != nil {
		t.Fatal(err)
	}
	if profile.Login != "boris" || profile.DisplayName != "Reader" || profile.Bio != "" {
		t.Fatalf("another account's profile was affected: %s", body)
	}
}

func TestRejectInvalidProfileChanges(t *testing.T) {
	server, db := newRegistrationServer(t)
	createAccount(t, server, "anna")
	session := loginAccount(t, server, "anna")
	for _, body := range []string{
		`{}`,
		`{"display_name":"   "}`,
		`{"bio":null}`,
		`{"avatar_url":"http://example.com/avatar.png"}`,
		`{"avatar_url":"https:///avatar.png"}`,
		`{"login":"another"}`,
		`{"password":"new-password"}`,
		`{"premium_until":"2099-01-01T00:00:00Z"}`,
	} {
		t.Run(body, func(t *testing.T) {
			response, data := requestJSON(t, server, "PATCH", "/api/v1/me", session.AccessToken, body)
			if response.StatusCode != 422 {
				t.Fatalf("expected 422, got %d: %s", response.StatusCode, data)
			}
		})
	}
	var user persistence.User
	if err := db.First(&user, "login = ?", "anna").Error; err != nil {
		t.Fatal(err)
	}
	if user.PremiumUntil != nil || user.DisplayName != "Reader" || user.Bio != "" || user.AvatarURL != nil {
		t.Fatal("invalid requests changed the profile")
	}
}
