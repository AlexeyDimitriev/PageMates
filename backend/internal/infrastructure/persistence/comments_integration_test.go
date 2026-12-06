//go:build integration

package persistence_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"pagemates/backend/internal/infrastructure/persistence"
	"pagemates/backend/internal/testutil"
	"pagemates/backend/migrations"
)

func TestCommentMigration(t *testing.T) {
	db := testutil.NewPostgres(t)
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	provider, err := migrations.NewProvider(pool)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.UpTo(t.Context(), 3); err != nil {
		t.Fatal(err)
	}
	user := persistence.User{Login: "reader", DisplayName: "Reader", PasswordHash: "test-hash"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	thread := persistence.Thread{AuthorID: user.ID, BookTitle: "Book", BookAuthor: "Author", Title: "Title", Body: "Body", TotalPages: 100}
	if err := db.Create(&thread).Error; err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, body, code string
		author, thread   uuid.UUID
	}{
		{"unknown author", "text", "23503", uuid.New(), thread.ID},
		{"unknown thread", "text", "23503", user.ID, uuid.New()},
		{"blank body", "  ", "23514", user.ID, thread.ID},
	} {
		t.Run(tc.name, func(t *testing.T) {
			row := persistence.Comment{AuthorID: tc.author, ThreadID: tc.thread, Body: tc.body}
			var pgErr *pgconn.PgError
			if err := db.Create(&row).Error; !errors.As(err, &pgErr) || pgErr.Code != tc.code {
				t.Fatalf("expected %s, got %v", tc.code, err)
			}
		})
	}
	if _, err := provider.Down(t.Context()); err != nil {
		t.Fatal(err)
	}
	if db.Migrator().HasTable(&persistence.Comment{}) {
		t.Fatal("comments remain after rollback")
	}
	if err := db.First(&persistence.Thread{}, "id = ?", thread.ID).Error; err != nil {
		t.Fatalf("rollback affected thread: %v", err)
	}
	if _, err := provider.UpTo(t.Context(), 3); err != nil {
		t.Fatal(err)
	}
	if !db.Migrator().HasTable(&persistence.Comment{}) {
		t.Fatal("comments missing after reapplying migration")
	}
}
