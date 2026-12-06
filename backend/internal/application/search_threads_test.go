package application

import (
	"errors"
	"fmt"
	"testing"

	"pagemates/backend/internal/domain"
)

func TestNormalizeSearchContexts(t *testing.T) {
	query := ThreadSearchQuery{Limit: 20, Protection: true, Contexts: []ReadingContext{
		{BookTitle: " ДЮНА ", BookAuthor: " Герберт ", Progress: 65},
		{BookTitle: " Азбука ", BookAuthor: " Автор ", Progress: 0},
	}}
	normalized, err := normalizeSearch(query)
	if err != nil {
		t.Fatal(err)
	}
	if normalized.Contexts[0].BookTitle != "азбука" || normalized.Contexts[1].BookTitle != "дюна" {
		t.Fatalf("unexpected contexts: %+v", normalized.Contexts)
	}
	if query.Contexts[0].BookTitle != " ДЮНА " {
		t.Fatal("normalization changed caller data")
	}
	query.Contexts = append(query.Contexts, ReadingContext{BookTitle: "дюна", BookAuthor: "герберт"})
	if _, err := normalizeSearch(query); !errors.Is(err, domain.ErrDuplicateReadingContext) {
		t.Fatalf("expected duplicate, got %v", err)
	}
}

func TestSearchContextLimit(t *testing.T) {
	query := ThreadSearchQuery{Limit: 20}
	for i := 0; i < 1000; i++ {
		query.Contexts = append(query.Contexts, ReadingContext{BookTitle: fmt.Sprint(i), BookAuthor: "Author"})
	}
	if _, err := normalizeSearch(query); err != nil {
		t.Fatal(err)
	}
	query.Contexts = append(query.Contexts, ReadingContext{BookTitle: "extra", BookAuthor: "Author"})
	var invalid *ValidationError
	if _, err := normalizeSearch(query); !errors.As(err, &invalid) {
		t.Fatalf("expected validation error, got %v", err)
	}
}
