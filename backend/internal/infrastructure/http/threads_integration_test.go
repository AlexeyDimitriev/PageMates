//go:build integration

package httpserver_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"pagemates/backend/internal/infrastructure/http/generated"
	"pagemates/backend/internal/infrastructure/persistence"
)

const threadBody = `{"book_title":" Дюна ","book_author":"Фрэнк Герберт","title":" Первая встреча ","body":"Обсудим героев","total_pages":500,"required_pages":300}`

func TestCreateThread(t *testing.T) {
	server, db := newRegistrationServer(t)
	createAccount(t, server, "anna")
	token := loginAccount(t, server, "anna").AccessToken
	if err := db.Model(&persistence.User{}).Where("login = ?", "anna").Update("premium_until", time.Now().Add(time.Hour)).Error; err != nil {
		t.Fatal(err)
	}
	var user persistence.User
	if err := db.First(&user, "login = ?", "anna").Error; err != nil {
		t.Fatal(err)
	}
	for _, pages := range []int{0, 300, 500} {
		t.Run(fmt.Sprint(pages), func(t *testing.T) {
			input := strings.Replace(threadBody, `"required_pages":300`, fmt.Sprintf(`"required_pages":%d`, pages), 1)
			response, body := requestJSON(t, server, "POST", "/api/v1/threads", token, input)
			if response.StatusCode != 201 {
				t.Fatalf("create thread: %d %s", response.StatusCode, body)
			}
			var thread generated.Thread
			if err := json.Unmarshal(body, &thread); err != nil {
				t.Fatal(err)
			}
			if response.Header.Get("Location") != "/api/v1/threads/"+thread.Id.String() {
				t.Fatal("incorrect Location")
			}
			if thread.Author.Id != user.ID || thread.Author.DisplayName != user.DisplayName || !thread.Author.AvatarUrl.IsNull() {
				t.Fatalf("unexpected author: %s", body)
			}
			if thread.BookTitle != "Дюна" || thread.Title != "Первая встреча" || thread.SpoilerLevel == nil || *thread.SpoilerLevel != float32(pages)/5 || thread.IsFollowedDirectly || thread.IsFollowedViaAuthor {
				t.Fatalf("unexpected thread: %s", body)
			}
			var stored persistence.Thread
			if err := db.First(&stored, "id = ?", thread.Id).Error; err != nil {
				t.Fatal(err)
			}
			if stored.AuthorID != user.ID || stored.TotalPages != 500 || stored.RequiredPages != pages || stored.Body != thread.Body || stored.CreatedAt.IsZero() || stored.UpdatedAt.IsZero() {
				t.Fatalf("unexpected stored thread: %+v", stored)
			}
		})
	}
}

func TestCreateThreadRequiresPremium(t *testing.T) {
	server, db := newRegistrationServer(t)
	createAccount(t, server, "anna")
	token := loginAccount(t, server, "anna").AccessToken
	response, body := requestJSON(t, server, "POST", "/api/v1/threads", "", threadBody)
	if response.StatusCode != 401 {
		t.Fatalf("anonymous request: %d %s", response.StatusCode, body)
	}
	for _, until := range []*time.Time{nil, timePointer(time.Now().Add(-time.Hour))} {
		if err := db.Model(&persistence.User{}).Where("login = ?", "anna").Update("premium_until", until).Error; err != nil {
			t.Fatal(err)
		}
		response, body := requestJSON(t, server, "POST", "/api/v1/threads", token, threadBody)
		var failure generated.Error
		if err := json.Unmarshal(body, &failure); err != nil {
			t.Fatal(err)
		}
		if response.StatusCode != 403 || failure.Code != generated.PREMIUMREQUIRED {
			t.Fatalf("inactive Premium: %d %s", response.StatusCode, body)
		}
	}
	var count int64
	if err := db.Model(&persistence.Thread{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("unauthorized request created a thread")
	}
}

func TestCreateThreadValidation(t *testing.T) {
	server, db := newRegistrationServer(t)
	createAccount(t, server, "anna")
	token := loginAccount(t, server, "anna").AccessToken
	if err := db.Model(&persistence.User{}).Where("login = ?", "anna").Update("premium_until", time.Now().Add(time.Hour)).Error; err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, old, replacement, field string }{
		{"zero total", `500`, `0`, "total_pages"},
		{"overflow", `500`, `2147483648`, "total_pages"},
		{"fraction", `500`, `5.5`, "total_pages"},
		{"negative threshold", `300`, `-1`, "required_pages"},
		{"threshold exceeds total", `300`, `501`, "required_pages"},
		{"missing threshold", `,"required_pages":300`, ``, "required_pages"},
		{"blank title", ` Первая встреча `, `   `, "title"},
		{"long title", ` Первая встреча `, strings.Repeat("я", 201), "title"},
		{"spoofed author", `"total_pages":500`, `"total_pages":500,"author_id":"other"`, "author_id"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response, body := requestJSON(t, server, "POST", "/api/v1/threads", token, strings.Replace(threadBody, tc.old, tc.replacement, 1))
			if response.StatusCode != 422 {
				t.Fatalf("validation: %d %s", response.StatusCode, body)
			}
			if !strings.Contains(string(body), `"body.`+tc.field+`"`) {
				t.Fatalf("missing field error: %s", body)
			}
		})
	}
	var count int64
	if err := db.Model(&persistence.Thread{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("invalid request created a thread")
	}
}

func timePointer(value time.Time) *time.Time { return &value }
