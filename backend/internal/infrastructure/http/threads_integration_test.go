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

func TestGetThread(t *testing.T) {
	server, db := newRegistrationServer(t)
	createAccount(t, server, "author")
	createAccount(t, server, "reader")
	token := loginAccount(t, server, "reader").AccessToken
	var author persistence.User
	if err := db.First(&author, "login = ?", "author").Error; err != nil {
		t.Fatal(err)
	}
	thread := persistence.Thread{AuthorID: author.ID, BookTitle: "Book", BookAuthor: "Writer", Title: "Secret title", Body: "Secret body", TotalPages: 500, RequiredPages: 300}
	if err := db.Create(&thread).Error; err != nil {
		t.Fatal(err)
	}
	path := "/api/v1/threads/" + thread.ID.String()
	for _, tc := range []struct {
		query  string
		status int
	}{
		{"", 403}, {"?reading_progress=60", 403}, {"?reading_progress=64.999999", 403},
		{"?reading_progress=65", 200}, {"?reading_progress=100", 200}, {"?spoiler_protection=false", 200},
		{"?reading_progress=-1", 400}, {"?reading_progress=101&spoiler_protection=false", 400},
		{"?reading_progress=NaN", 400}, {"?reading_progress=Inf", 400}, {"?reading_progress=abc", 400},
		{"?spoiler_protection=abc", 400},
	} {
		t.Run(tc.query, func(t *testing.T) {
			response, body := requestJSON(t, server, "GET", path+tc.query, token, "")
			if response.StatusCode != tc.status {
				t.Fatalf("get thread: %d %s", response.StatusCode, body)
			}
			if tc.status == 200 {
				var result generated.Thread
				if err := json.Unmarshal(body, &result); err != nil {
					t.Fatal(err)
				}
				if result.Id != thread.ID || result.Author.Id != author.ID || result.Body != thread.Body || result.TotalPages != 500 || result.RequiredPages != 300 {
					t.Fatalf("unexpected thread: %s", body)
				}
			} else {
				var failure generated.Error
				if err := json.Unmarshal(body, &failure); err != nil {
					t.Fatal(err)
				}
				if tc.status == 403 && failure.Code != generated.SPOILERBLOCKED {
					t.Fatalf("unexpected error: %s", body)
				}
				if tc.status == 400 && failure.Code != generated.INVALIDARGUMENT {
					t.Fatalf("unexpected error: %s", body)
				}
				if strings.Contains(string(body), thread.Title) || strings.Contains(string(body), thread.Body) {
					t.Fatalf("spoiler leaked: %s", body)
				}
			}
		})
	}
	response, body := requestJSON(t, server, "GET", path, "", "")
	if response.StatusCode != 401 {
		t.Fatalf("anonymous request: %d %s", response.StatusCode, body)
	}
	for _, tc := range []struct {
		id     string
		status int
	}{{"not-a-uuid", 400}, {"00000000-0000-4000-8000-000000000001", 404}} {
		response, body := requestJSON(t, server, "GET", "/api/v1/threads/"+tc.id, token, "")
		if response.StatusCode != tc.status {
			t.Fatalf("invalid or missing thread: %d %s", response.StatusCode, body)
		}
	}
	if err := db.Where("login = ?", "reader").Delete(&persistence.User{}).Error; err != nil {
		t.Fatal(err)
	}
	response, body = requestJSON(t, server, "GET", path+"?reading_progress=100", token, "")
	if response.StatusCode != 401 {
		t.Fatalf("deleted reader: %d %s", response.StatusCode, body)
	}
}
