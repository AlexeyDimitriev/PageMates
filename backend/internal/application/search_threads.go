package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"pagemates/backend/internal/domain"
)

type ReadingContext struct {
	BookTitle  string  `json:"title"`
	BookAuthor string  `json:"author"`
	Progress   float64 `json:"progress"`
}

type ThreadSearchQuery struct {
	UserID       string
	BookTitle    *string
	BookAuthor   *string
	AuthorID     *string
	FollowedOnly bool
	Protection   bool
	Contexts     []ReadingContext
	Limit        int
}

type ThreadSearchPosition struct {
	Score     float64
	CreatedAt time.Time
	ID        string
}

type ThreadSearchItem struct {
	Thread   domain.Thread
	Position ThreadSearchPosition
}

type ThreadSearchRepository interface {
	Search(context.Context, ThreadSearchQuery, *ThreadSearchPosition) ([]ThreadSearchItem, error)
}

type SearchCursor struct {
	Fingerprint string
	After       ThreadSearchPosition
	ExpiresAt   time.Time
}

type SearchCursorCodec interface {
	Encode(SearchCursor) (string, error)
	Decode(string) (SearchCursor, error)
}

type ThreadPage struct {
	Items      []domain.Thread
	NextCursor *string
}

type SearchThreads struct {
	users   ThreadAuthorRepository
	threads ThreadSearchRepository
	cursors SearchCursorCodec
}

func NewSearchThreads(users ThreadAuthorRepository, threads ThreadSearchRepository, cursors SearchCursorCodec) *SearchThreads {
	return &SearchThreads{users: users, threads: threads, cursors: cursors}
}

func (s *SearchThreads) Execute(ctx context.Context, query ThreadSearchQuery, cursor *string) (ThreadPage, error) {
	if _, err := s.users.FindByID(ctx, query.UserID); err != nil {
		return ThreadPage{}, err
	}
	query, err := normalizeSearch(query)
	if err != nil {
		return ThreadPage{}, err
	}
	data, err := json.Marshal(query)
	if err != nil {
		return ThreadPage{}, err
	}
	hash := sha256.Sum256(data)
	fingerprint := hex.EncodeToString(hash[:])
	var after *ThreadSearchPosition
	expiresAt := time.Now().Add(24 * time.Hour)
	if cursor != nil {
		value, err := s.cursors.Decode(*cursor)
		if err != nil {
			return ThreadPage{}, err
		}
		if value.Fingerprint != fingerprint || !value.ExpiresAt.After(time.Now()) {
			return ThreadPage{}, domain.ErrInvalidCursor
		}
		after = &value.After
		expiresAt = value.ExpiresAt
	}
	page := ThreadPage{Items: make([]domain.Thread, 0)}
	if query.FollowedOnly {
		return page, nil
	}
	items, err := s.threads.Search(ctx, query, after)
	if err != nil {
		return ThreadPage{}, err
	}
	if len(items) > query.Limit {
		items = items[:query.Limit]
		next, err := s.cursors.Encode(SearchCursor{Fingerprint: fingerprint, After: items[len(items)-1].Position, ExpiresAt: expiresAt})
		if err != nil {
			return ThreadPage{}, err
		}
		page.NextCursor = &next
	}
	for _, item := range items {
		page.Items = append(page.Items, item.Thread)
	}
	return page, nil
}

func normalizeSearch(query ThreadSearchQuery) (ThreadSearchQuery, error) {
	var fields []FieldViolation
	normalize := func(field, value string) string {
		value = strings.ToLower(strings.TrimSpace(value))
		size := utf8.RuneCountInString(value)
		if !utf8.ValidString(value) || size < 1 || size > 300 || strings.ContainsRune(value, 0) {
			fields = append(fields, FieldViolation{Field: field, Message: "Укажите от 1 до 300 символов без нулевого символа."})
		}
		return value
	}
	if query.BookTitle != nil {
		value := normalize("book_title", *query.BookTitle)
		query.BookTitle = &value
	}
	if query.BookAuthor != nil {
		value := normalize("book_author", *query.BookAuthor)
		query.BookAuthor = &value
	}
	if query.Limit < 1 || query.Limit > 100 {
		fields = append(fields, FieldViolation{Field: "limit", Message: "Укажите размер страницы от 1 до 100."})
	}
	if len(query.Contexts) > 1000 {
		fields = append(fields, FieldViolation{Field: "reading_contexts", Message: "Допускается не более 1000 контекстов."})
	}
	query.Contexts = append([]ReadingContext{}, query.Contexts...)
	seen := make(map[[2]string]bool)
	duplicate := false
	for i := range query.Contexts {
		item := &query.Contexts[i]
		prefix := fmt.Sprintf("reading_contexts[%d].", i)
		item.BookTitle = normalize(prefix+"book_title", item.BookTitle)
		item.BookAuthor = normalize(prefix+"book_author", item.BookAuthor)
		if math.IsNaN(item.Progress) || math.IsInf(item.Progress, 0) || item.Progress < 0 || item.Progress > 100 {
			fields = append(fields, FieldViolation{Field: prefix + "reading_progress", Message: "Укажите прогресс от 0 до 100."})
		}
		key := [2]string{item.BookTitle, item.BookAuthor}
		if seen[key] {
			duplicate = true
		}
		seen[key] = true
	}
	if len(fields) > 0 {
		return query, &ValidationError{Fields: fields}
	}
	if duplicate {
		return query, domain.ErrDuplicateReadingContext
	}
	sort.Slice(query.Contexts, func(i, j int) bool {
		a, b := query.Contexts[i], query.Contexts[j]
		if a.BookTitle != b.BookTitle {
			return a.BookTitle < b.BookTitle
		}
		return a.BookAuthor < b.BookAuthor
	})
	return query, nil
}
