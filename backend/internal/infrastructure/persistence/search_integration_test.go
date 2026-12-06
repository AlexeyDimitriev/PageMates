//go:build integration

package persistence_test

import (
	"testing"

	"pagemates/backend/internal/infrastructure/persistence"
	"pagemates/backend/internal/testutil"
	"pagemates/backend/migrations"
)

func TestSearchMigration(t *testing.T) {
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
	if !db.Migrator().HasIndex(&persistence.Thread{}, "threads_book_title_idx") {
		t.Fatal("search index missing")
	}
	user := persistence.User{Login: "reader", DisplayName: "Reader", PasswordHash: "test-hash"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	thread := persistence.Thread{AuthorID: user.ID, BookTitle: "Book", BookAuthor: "Author", Title: "Title", Body: "Body", TotalPages: 100}
	if err := db.Create(&thread).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := provider.Down(t.Context()); err != nil {
		t.Fatal(err)
	}
	if db.Migrator().HasIndex(&persistence.Thread{}, "threads_book_title_idx") {
		t.Fatal("index remains after rollback")
	}
	if err := db.First(&persistence.Thread{}, "id = ?", thread.ID).Error; err != nil {
		t.Fatalf("rollback affected thread: %v", err)
	}
	if _, err := provider.Up(t.Context()); err != nil {
		t.Fatal(err)
	}
	if !db.Migrator().HasIndex(&persistence.Thread{}, "threads_book_title_idx") {
		t.Fatal("index missing after reapplying migration")
	}
}
