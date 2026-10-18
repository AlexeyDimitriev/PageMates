//go:build integration

package persistence_test

import (
	"context"
	"errors"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"pagemates/backend/internal/infrastructure/persistence"
	"pagemates/backend/migrations"
)

func TestUserMigration(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Fatal("TEST_DATABASE_URL is required for integration tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	admin, err := persistence.Open(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	adminPool, err := admin.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = adminPool.Close() })
	schema := "test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if err := admin.WithContext(ctx).Exec("CREATE SCHEMA " + schema).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		if err := admin.WithContext(cleanupCtx).Exec("DROP SCHEMA " + schema + " CASCADE").Error; err != nil {
			t.Error(err)
		}
	})
	u, err := url.Parse(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	query := u.Query()
	query.Set("search_path", schema)
	u.RawQuery = query.Encode()
	db, err := persistence.Open(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pool.Close() })
	provider, err := migrations.NewProvider(pool)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatal(err)
	}
	if results, err := provider.Up(ctx); err != nil || len(results) != 0 {
		t.Fatalf("repeated migration: results=%v error=%v", results, err)
	}
	db = db.WithContext(ctx)
	user := persistence.User{Login: "reader", PasswordHash: "test-hash", DisplayName: "Читатель"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	if user.ID == uuid.Nil || user.CreatedAt.IsZero() || user.UpdatedAt.IsZero() {
		t.Fatal("missing generated identity or timestamps")
	}
	var stored persistence.User
	if err := db.First(&stored, "id = ?", user.ID).Error; err != nil {
		t.Fatal(err)
	}
	if stored.Login != user.Login || stored.DisplayName != user.DisplayName || stored.PasswordHash != user.PasswordHash || stored.Bio != "" || stored.AvatarURL != nil || stored.PremiumUntil != nil {
		t.Fatalf("unexpected stored user: id=%s", stored.ID)
	}
	if err := db.Model(&stored).Update("bio", "Люблю читать").Error; err != nil {
		t.Fatal(err)
	}
	var updated persistence.User
	if err := db.First(&updated, "id = ?", user.ID).Error; err != nil {
		t.Fatal(err)
	}
	if updated.Bio != "Люблю читать" || !updated.UpdatedAt.After(user.UpdatedAt) {
		t.Fatal("profile update did not persist or advance updated_at")
	}
	for _, tc := range []struct{ name, login, displayName, code string }{
		{"duplicate login", "reader", "Reader", "23505"},
		{"unnormalized login", "Reader", "Reader", "23514"},
		{"short login", "ab", "Reader", "23514"},
		{"blank display name", "another", "   ", "23514"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			candidate := persistence.User{Login: tc.login, PasswordHash: "test-hash", DisplayName: tc.displayName}
			err := db.Create(&candidate).Error
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.Code != tc.code {
				t.Fatalf("expected PostgreSQL error %s, got %v", tc.code, err)
			}
		})
	}
	if _, err := provider.Down(ctx); err != nil {
		t.Fatal(err)
	}
	var table *string
	if err := db.Raw("SELECT to_regclass('users')::text").Scan(&table).Error; err != nil {
		t.Fatal(err)
	}
	if table != nil {
		t.Fatal("users table remains after rollback")
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.First(&persistence.User{}, "id = ?", user.ID).Error; !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected empty table after reapplying migration, got %v", err)
	}
}
