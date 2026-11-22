//go:build integration

package httpserver_test

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"pagemates/backend/internal/infrastructure/http/generated"
	"pagemates/backend/internal/infrastructure/persistence"
	"pagemates/backend/internal/infrastructure/security"
)

func TestCreateComment(t *testing.T) {
	server, db, token, thread := commentSetup(t)
	path := "/api/v1/threads/" + thread.ID.String() + "/comments?reading_progress=65"
	response, body := requestJSON(t, server, "POST", path, token, `{"body":"  Первая строка\nВторая строка  "}`)
	if response.StatusCode != 201 {
		t.Fatalf("create comment: %d %s", response.StatusCode, body)
	}
	var comment generated.Comment
	if err := json.Unmarshal(body, &comment); err != nil {
		t.Fatal(err)
	}
	if comment.Body != "Первая строка\nВторая строка" || comment.Author.Id != thread.AuthorID || comment.ThreadId != thread.ID || !comment.Author.AvatarUrl.IsNull() {
		t.Fatalf("unexpected comment: %s", body)
	}
	var stored persistence.Comment
	if err := db.First(&stored, "id = ?", comment.Id).Error; err != nil {
		t.Fatal(err)
	}
	if stored.Body != comment.Body || stored.AuthorID != comment.Author.Id || stored.CreatedAt.IsZero() || stored.UpdatedAt.IsZero() {
		t.Fatalf("unexpected stored comment: %+v", stored)
	}
	for _, input := range []string{`{}`, `{"body":null}`, `{"body":42}`, `{"body":"   "}`, `{"body":"text","author_id":"other"}`, `{"body":"\u0000"}`, fmt.Sprintf(`{"body":%q}`, strings.Repeat("я", 10001))} {
		response, body := requestJSON(t, server, "POST", path, token, input)
		if response.StatusCode != 422 {
			t.Fatalf("invalid body: %d %s", response.StatusCode, body)
		}
	}
	var count int64
	if err := db.Model(&persistence.Comment{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("invalid comments saved: count=%d", count)
	}
}

func TestCommentsAccess(t *testing.T) {
	server, db, token, thread := commentSetup(t)
	path := "/api/v1/threads/" + thread.ID.String() + "/comments"
	for _, method := range []string{"GET", "POST"} {
		for _, tc := range []struct {
			query, auth string
			status      int
			code        generated.ErrorCode
		}{
			{"", "", 401, generated.UNAUTHORIZED},
			{"", token, 403, generated.SPOILERBLOCKED},
			{"?reading_progress=64.999999", token, 403, generated.SPOILERBLOCKED},
			{"?reading_progress=101&spoiler_protection=false", token, 400, generated.INVALIDARGUMENT},
		} {
			response, body := requestJSON(t, server, method, path+tc.query, tc.auth, `{"body":"hidden comment"}`)
			var failure generated.Error
			if err := json.Unmarshal(body, &failure); err != nil {
				t.Fatal(err)
			}
			if response.StatusCode != tc.status || failure.Code != tc.code {
				t.Fatalf("%s: %d %s", method, response.StatusCode, body)
			}
			if strings.Contains(string(body), "hidden") {
				t.Fatalf("spoiler leaked: %s", body)
			}
		}
		response, body := requestJSON(t, server, method, "/api/v1/threads/"+uuid.NewString()+"/comments", token, `{"body":"text"}`)
		if response.StatusCode != 404 {
			t.Fatalf("missing thread: %d %s", response.StatusCode, body)
		}
	}
	var count int64
	if err := db.Model(&persistence.Comment{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("blocked comment was saved")
	}
	for _, query := range []string{"?reading_progress=100", "?spoiler_protection=false"} {
		response, body := requestJSON(t, server, "POST", path+query, token, `{"body":"allowed"}`)
		if response.StatusCode != 201 {
			t.Fatalf("allowed comment: %d %s", response.StatusCode, body)
		}
	}
}

func TestCommentsPagination(t *testing.T) {
	server, db, token, thread := commentSetup(t)
	path := "/api/v1/threads/" + thread.ID.String() + "/comments?reading_progress=65"
	page := readComments(t, server, path, token)
	if len(page.Items) != 0 || !page.NextCursor.IsNull() {
		t.Fatalf("expected empty page: %+v", page)
	}
	stamp := time.Date(2026, 11, 21, 12, 0, 0, 123456000, time.UTC)
	ids := []string{"00000000-0000-4000-8000-000000000001", "00000000-0000-4000-8000-000000000002", "00000000-0000-4000-8000-000000000003"}
	for i := len(ids) - 1; i >= 0; i-- {
		row := persistence.Comment{ID: uuid.MustParse(ids[i]), ThreadID: thread.ID, AuthorID: thread.AuthorID, Body: fmt.Sprint(i), CreatedAt: stamp, UpdatedAt: stamp}
		if err := db.Create(&row).Error; err != nil {
			t.Fatal(err)
		}
	}
	nextPath := path + "&limit=1"
	for i, id := range ids {
		page = readComments(t, server, nextPath, token)
		if len(page.Items) != 1 || page.Items[0].Id.String() != id {
			t.Fatalf("page %d: %+v", i, page)
		}
		if i == len(ids)-1 {
			if !page.NextCursor.IsNull() {
				t.Fatal("last page has cursor")
			}
		} else {
			cursor, err := page.NextCursor.Get()
			if err != nil {
				t.Fatal(err)
			}
			nextPath = path + "&limit=1&cursor=" + url.QueryEscape(cursor)
		}
	}
}

func TestCommentsCursorValidation(t *testing.T) {
	server, db, token, thread := commentSetup(t)
	path := "/api/v1/threads/" + thread.ID.String() + "/comments?reading_progress=65&limit=1"
	for i := 0; i < 2; i++ {
		row := persistence.Comment{ThreadID: thread.ID, AuthorID: thread.AuthorID, Body: "text"}
		if err := db.Create(&row).Error; err != nil {
			t.Fatal(err)
		}
	}
	page := readComments(t, server, path, token)
	cursor, err := page.NextCursor.Get()
	if err != nil {
		t.Fatal(err)
	}
	codec := security.NewCommentCursors(testAuthSecret)
	expired, err := codec.Decode(cursor)
	if err != nil {
		t.Fatal(err)
	}
	expired.ExpiresAt = time.Now().Add(-time.Hour)
	expiredToken, err := codec.Encode(expired)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "broken", cursor + "x", expiredToken} {
		response, body := requestJSON(t, server, "GET", path+"&cursor="+url.QueryEscape(bad), token, "")
		if response.StatusCode != 400 || !strings.Contains(string(body), "INVALID_CURSOR") {
			t.Fatalf("invalid cursor: %d %s", response.StatusCode, body)
		}
	}
	for _, changed := range []string{strings.Replace(path, "limit=1", "limit=2", 1), strings.Replace(path, "progress=65", "progress=66", 1), path + "&spoiler_protection=false"} {
		response, body := requestJSON(t, server, "GET", changed+"&cursor="+url.QueryEscape(cursor), token, "")
		if response.StatusCode != 400 || !strings.Contains(string(body), "INVALID_CURSOR") {
			t.Fatalf("changed context: %d %s", response.StatusCode, body)
		}
	}
	otherThread := thread
	otherThread.ID = uuid.New()
	if err := db.Create(&otherThread).Error; err != nil {
		t.Fatal(err)
	}
	otherPath := strings.Replace(path, thread.ID.String(), otherThread.ID.String(), 1)
	response, body := requestJSON(t, server, "GET", otherPath+"&cursor="+url.QueryEscape(cursor), token, "")
	if response.StatusCode != 400 || !strings.Contains(string(body), "INVALID_CURSOR") {
		t.Fatalf("another thread: %d %s", response.StatusCode, body)
	}
	createAccount(t, server, "another")
	otherToken := loginAccount(t, server, "another").AccessToken
	response, body = requestJSON(t, server, "GET", path+"&cursor="+url.QueryEscape(cursor), otherToken, "")
	if response.StatusCode != 400 || !strings.Contains(string(body), "INVALID_CURSOR") {
		t.Fatalf("another reader: %d %s", response.StatusCode, body)
	}
	for _, limit := range []string{"0", "101", "1.5"} {
		response, body := requestJSON(t, server, "GET", strings.Replace(path, "limit=1", "limit="+limit, 1), token, "")
		if response.StatusCode != 400 {
			t.Fatalf("invalid limit: %d %s", response.StatusCode, body)
		}
	}
}

func commentSetup(t *testing.T) (*httptest.Server, *gorm.DB, string, persistence.Thread) {
	t.Helper()
	server, db := newRegistrationServer(t)
	createAccount(t, server, "reader")
	token := loginAccount(t, server, "reader").AccessToken
	var user persistence.User
	if err := db.First(&user, "login = ?", "reader").Error; err != nil {
		t.Fatal(err)
	}
	thread := persistence.Thread{AuthorID: user.ID, BookTitle: "Book", BookAuthor: "Author", Title: "hidden title", Body: "hidden body", TotalPages: 500, RequiredPages: 300}
	if err := db.Create(&thread).Error; err != nil {
		t.Fatal(err)
	}
	return server, db, token, thread
}

func readComments(t *testing.T, server *httptest.Server, path, token string) generated.CommentPage {
	t.Helper()
	response, body := requestJSON(t, server, "GET", path, token, "")
	if response.StatusCode != 200 {
		t.Fatalf("list comments: %d %s", response.StatusCode, body)
	}
	var page generated.CommentPage
	if err := json.Unmarshal(body, &page); err != nil {
		t.Fatal(err)
	}
	if page.Items == nil {
		t.Fatal("items must be an array")
	}
	return page
}
