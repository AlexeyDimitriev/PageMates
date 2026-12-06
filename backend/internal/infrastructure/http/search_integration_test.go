//go:build integration

package httpserver_test

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"pagemates/backend/internal/infrastructure/http/generated"
	"pagemates/backend/internal/infrastructure/persistence"
	"pagemates/backend/internal/infrastructure/security"
)

func TestSearchThreads(t *testing.T) {
	server, db, token, base := commentSetup(t)
	if err := db.Delete(&base).Error; err != nil {
		t.Fatal(err)
	}
	rows := []persistence.Thread{
		{BookTitle: "Дюна", BookAuthor: "Фрэнк Герберт", RequiredPages: 60, Title: "hidden exact"},
		{BookTitle: "Дюна Мессия", BookAuthor: "Фрэнк Герберт", RequiredPages: 0, Title: "similar"},
		{BookTitle: "Дюна", BookAuthor: "Другой писатель", RequiredPages: 0, Title: "other writer"},
		{BookTitle: "Дюна Мессия", BookAuthor: "Фрэнк Герберт", RequiredPages: 1, Title: "hidden similar"},
	}
	for i := range rows {
		rows[i].AuthorID = base.AuthorID
		rows[i].TotalPages = 100
		rows[i].Body = "private body"
		if err := db.Create(&rows[i]).Error; err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name, input string
		ids         []uuid.UUID
	}{
		{"exact before fuzzy", `{"book_title":" ДЮНА "}`, []uuid.UUID{rows[2].ID}},
		{"blocked exact allows fuzzy", `{"book_title":"Дюна","book_author":" ФРЭНК ГЕРБЕРТ "}`, []uuid.UUID{rows[1].ID}},
		{"below margin", `{"book_title":"Дюна","book_author":"Фрэнк Герберт","reading_contexts":[{"book_title":"Дюна","book_author":"Фрэнк Герберт","reading_progress":64.999999}]}`, []uuid.UUID{rows[1].ID}},
		{"at margin", `{"book_title":"Дюна","book_author":"Фрэнк Герберт","reading_contexts":[{"book_title":" ДЮНА ","book_author":"ФРЭНК ГЕРБЕРТ","reading_progress":65}]}`, []uuid.UUID{rows[0].ID}},
		{"no progress transfer", `{"book_title":"Дюна Мессия","book_author":"Фрэнк Герберт","reading_contexts":[{"book_title":"Дюна","book_author":"Фрэнк Герберт","reading_progress":100}]}`, []uuid.UUID{rows[1].ID}},
		{"disabled", `{"book_title":"Дюна","book_author":"Фрэнк Герберт","spoiler_protection":false}`, []uuid.UUID{rows[0].ID}},
		{"followed only", `{"followed_only":true}`, nil},
		{"unknown author", fmt.Sprintf(`{"author_id":%q}`, uuid.NewString()), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			page := searchPage(t, server, token, tc.input)
			if len(page.Items) != len(tc.ids) {
				t.Fatalf("unexpected page: %+v", page)
			}
			for i, id := range tc.ids {
				if page.Items[i].Id != id {
					t.Fatalf("unexpected item: %+v", page.Items[i])
				}
			}
		})
	}
	page := searchPage(t, server, token, fmt.Sprintf(`{"book_title":"Дюна","book_author":"Другой писатель","author_id":%q}`, base.AuthorID))
	if len(page.Items) != 1 || page.Items[0].Id != rows[2].ID {
		t.Fatal("combined filters failed")
	}
}

func TestSearchValidation(t *testing.T) {
	server, _, token, _ := commentSetup(t)
	for _, input := range []string{
		`{"unknown":true}`, `{"book_title":null}`, `{"book_title":"  "}`, `{"author_id":"wrong"}`, `{"limit":0}`, `{"limit":101}`, `{"limit":1.5}`,
		`{"spoiler_protection":"false"}`, `{"reading_contexts":null}`, `{"reading_contexts":[null]}`,
		`{"reading_contexts":[{"book_title":"Book","book_author":"Author"}]}`,
		`{"reading_contexts":[{"book_title":"Book","book_author":"Author","reading_progress":0,"unknown":0}]}`,
		`{"spoiler_protection":false,"reading_contexts":[{"book_title":"Book","book_author":"Author","reading_progress":101}]}`,
	} {
		response, body := requestJSON(t, server, "POST", "/api/v1/threads/search", token, input)
		if response.StatusCode != 422 {
			t.Fatalf("validation: %d %s", response.StatusCode, body)
		}
	}
	duplicate := `{"reading_contexts":[{"book_title":"Book","book_author":"Author","reading_progress":10},{"book_title":" BOOK ","book_author":" AUTHOR ","reading_progress":20}]}`
	response, body := requestJSON(t, server, "POST", "/api/v1/threads/search", token, duplicate)
	if response.StatusCode != 422 || !strings.Contains(string(body), "DUPLICATE_READING_CONTEXT") {
		t.Fatalf("duplicate: %d %s", response.StatusCode, body)
	}
	response, body = requestJSON(t, server, "POST", "/api/v1/threads/search", "", "{}")
	if response.StatusCode != 401 {
		t.Fatalf("anonymous: %d %s", response.StatusCode, body)
	}
}

func TestSearchPagination(t *testing.T) {
	server, db, token, base := commentSetup(t)
	if err := db.Delete(&base).Error; err != nil {
		t.Fatal(err)
	}
	ids := []string{"00000000-0000-4000-8000-000000000003", "00000000-0000-4000-8000-000000000002", "00000000-0000-4000-8000-000000000001"}
	stamp := time.Date(2026, 12, 6, 12, 0, 0, 123456000, time.UTC)
	for _, id := range ids {
		row := persistence.Thread{ID: uuid.MustParse(id), AuthorID: base.AuthorID, BookTitle: "Дюна", BookAuthor: "Герберт", Title: "visible", Body: "private body", TotalPages: 100, CreatedAt: stamp, UpdatedAt: stamp}
		if err := db.Create(&row).Error; err != nil {
			t.Fatal(err)
		}
	}
	for _, title := range []string{"", "Дюна", "Дюн"} {
		input := map[string]any{"limit": 1}
		if title != "" {
			input["book_title"] = title
		}
		for i, id := range ids {
			data, _ := json.Marshal(input)
			page := searchPage(t, server, token, string(data))
			if len(page.Items) != 1 || page.Items[0].Id.String() != id {
				t.Fatalf("page %d for %q: %+v", i, title, page)
			}
			if i == len(ids)-1 {
				if !page.NextCursor.IsNull() {
					t.Fatal("cursor on final page")
				}
			} else {
				cursor, err := page.NextCursor.Get()
				if err != nil {
					t.Fatal(err)
				}
				input["cursor"] = cursor
			}
		}
	}
}

func TestSearchCursor(t *testing.T) {
	server, db, token, base := commentSetup(t)
	if err := db.Model(&base).Update("required_pages", 0).Error; err != nil {
		t.Fatal(err)
	}
	other := base
	other.ID = uuid.New()
	if err := db.Create(&other).Error; err != nil {
		t.Fatal(err)
	}
	page := searchPage(t, server, token, `{"limit":1}`)
	cursor, err := page.NextCursor.Get()
	if err != nil {
		t.Fatal(err)
	}
	codec := security.NewSearchCursors(testAuthSecret)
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
		response, body := requestJSON(t, server, "POST", "/api/v1/threads/search", token, fmt.Sprintf(`{"limit":1,"cursor":%q}`, bad))
		if response.StatusCode != 400 || !strings.Contains(string(body), "INVALID_CURSOR") {
			t.Fatalf("bad cursor: %d %s", response.StatusCode, body)
		}
	}
	for _, change := range []string{`"limit":2`, `"limit":1,"spoiler_protection":false`, `"limit":1,"book_title":"Book"`, `"limit":1,"followed_only":true`, `"limit":1,"reading_contexts":[{"book_title":"Book","book_author":"Author","reading_progress":100}]`} {
		response, body := requestJSON(t, server, "POST", "/api/v1/threads/search", token, fmt.Sprintf(`{%s,"cursor":%q}`, change, cursor))
		if response.StatusCode != 400 || !strings.Contains(string(body), "INVALID_CURSOR") {
			t.Fatalf("changed context: %d %s", response.StatusCode, body)
		}
	}
	contexts := `[{"book_title":" Book ","book_author":" Author ","reading_progress":65},{"book_title":"Other","book_author":"Writer","reading_progress":0}]`
	normalizedPage := searchPage(t, server, token, `{"limit":1,"reading_contexts":`+contexts+`}`)
	normalizedCursor, err := normalizedPage.NextCursor.Get()
	if err != nil {
		t.Fatal(err)
	}
	normalizedPage = searchPage(t, server, token, fmt.Sprintf(`{"limit":1,"cursor":%q,"reading_contexts":[{"book_title":"other","book_author":"writer","reading_progress":0},{"book_title":"book","book_author":"author","reading_progress":65}]}`, normalizedCursor))
	if len(normalizedPage.Items) != 1 || !normalizedPage.NextCursor.IsNull() {
		t.Fatal("equivalent contexts broke pagination")
	}
	createAccount(t, server, "another")
	otherToken := loginAccount(t, server, "another").AccessToken
	response, body := requestJSON(t, server, "POST", "/api/v1/threads/search", otherToken, fmt.Sprintf(`{"limit":1,"cursor":%q}`, cursor))
	if response.StatusCode != 400 {
		t.Fatalf("another reader: %d %s", response.StatusCode, body)
	}
}

func searchPage(t *testing.T, server *httptest.Server, token, input string) generated.ThreadPage {
	t.Helper()
	response, body := requestJSON(t, server, "POST", "/api/v1/threads/search", token, input)
	if response.StatusCode != 200 {
		t.Fatalf("search: %d %s", response.StatusCode, body)
	}
	if strings.Contains(string(body), `"body":`) || strings.Contains(string(body), "private body") {
		t.Fatalf("search exposes body: %s", body)
	}
	var page generated.ThreadPage
	if err := json.Unmarshal(body, &page); err != nil {
		t.Fatal(err)
	}
	if page.Items == nil {
		t.Fatal("items must be array")
	}
	return page
}
