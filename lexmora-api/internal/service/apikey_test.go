package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/ArminDashti/lexmora-api/internal/domain"
	"github.com/ArminDashti/lexmora-api/internal/repository"
	"github.com/google/uuid"
	_ "modernc.org/sqlite"
)

const apiKeySchema = `
	CREATE TABLE users (
		id TEXT PRIMARY KEY, username TEXT NOT NULL, email TEXT NOT NULL DEFAULT '',
		first_name TEXT NOT NULL DEFAULT '', last_name TEXT NOT NULL DEFAULT '',
		role TEXT NOT NULL DEFAULT 'user', is_active INTEGER NOT NULL DEFAULT 1,
		auth_provider TEXT NOT NULL DEFAULT 'password', oauth_subject TEXT NOT NULL DEFAULT '',
		email_verified INTEGER NOT NULL DEFAULT 0, password_hash TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f', 'now')),
		updated_at DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f', 'now')),
		last_login_at DATETIME,
		last_login_ip TEXT NOT NULL DEFAULT '',
		last_login_user_agent TEXT NOT NULL DEFAULT '',
		login_count INTEGER NOT NULL DEFAULT 0);
	CREATE TABLE api_keys (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		name TEXT NOT NULL DEFAULT '',
		key_hash TEXT NOT NULL UNIQUE,
		key_prefix TEXT NOT NULL DEFAULT '',
		last_used_at DATETIME,
		created_at DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f', 'now')));`

func newApiKeyTestService(t *testing.T) (*ApiKeyService, *repository.UserRepository, *sql.DB) {
	t.Helper()
	ctx := context.Background()
	db, err := sql.Open("sqlite", ":memory:?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(ctx, apiKeySchema); err != nil {
		t.Fatal(err)
	}
	userRepo := repository.NewUserRepository(db)
	return NewApiKeyService(userRepo, repository.NewApiKeyRepository(db)), userRepo, db
}

func mustCreateUser(t *testing.T, repo *repository.UserRepository, email string, active bool) *domain.User {
	t.Helper()
	user, err := repo.Create(context.Background(), repository.CreateUserInput{
		Username: email, Email: email, FirstName: "Test", LastName: "User",
		Role: domain.RoleUser, IsActive: active, PasswordHash: "x",
	})
	if err != nil {
		t.Fatal(err)
	}
	return user
}

func TestApiKeyLifecycle(t *testing.T) {
	ctx := context.Background()
	svc, userRepo, _ := newApiKeyTestService(t)
	owner := mustCreateUser(t, userRepo, "owner@lexmora.local", true)
	other := mustCreateUser(t, userRepo, "other@lexmora.local", true)

	created, err := svc.Create(ctx, owner.ID, "  my script  ")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(created.Key, domain.ApiKeyTokenPrefix) || len(created.Key) != 67 {
		t.Fatalf("token = %q, want lx_ + 64 hex chars", created.Key)
	}
	if created.Name != "my script" || !strings.HasPrefix(created.Key, created.KeyPrefix) {
		t.Fatalf("created = %+v", created)
	}

	keys, err := svc.List(ctx, owner.ID)
	if err != nil || len(keys) != 1 || keys[0].ID != created.ID {
		t.Fatalf("list = %+v err=%v", keys, err)
	}

	user, key, err := svc.Authenticate(ctx, created.Key)
	if err != nil || user.ID != owner.ID || key.ID != created.ID {
		t.Fatalf("authenticate = %v %v err=%v", user, key, err)
	}
	if _, _, err := svc.Authenticate(ctx, "lx_0000"); !errors.Is(err, ErrInvalidApiKey) {
		t.Fatalf("bad token err = %v", err)
	}

	// Another user cannot revoke the owner's key, and it keeps working.
	if err := svc.Revoke(ctx, other.ID, created.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("foreign revoke err = %v", err)
	}
	if _, _, err := svc.Authenticate(ctx, created.Key); err != nil {
		t.Fatalf("key must survive foreign revoke: %v", err)
	}

	if err := svc.Revoke(ctx, owner.ID, created.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.Authenticate(ctx, created.Key); !errors.Is(err, ErrInvalidApiKey) {
		t.Fatalf("revoked token err = %v", err)
	}
}

func TestApiKeyCreateValidationAndDisabledUser(t *testing.T) {
	ctx := context.Background()
	svc, userRepo, _ := newApiKeyTestService(t)

	if _, err := svc.Create(ctx, uuid.New(), "x"); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("unknown user err = %v", err)
	}
	disabled := mustCreateUser(t, userRepo, "off@lexmora.local", false)
	if _, err := svc.Create(ctx, disabled.ID, "x"); !errors.Is(err, ErrAccountDisabled) {
		t.Fatalf("disabled user err = %v", err)
	}

	active := mustCreateUser(t, userRepo, "on@lexmora.local", true)
	if _, err := svc.Create(ctx, active.ID, strings.Repeat("a", 101)); !errors.Is(err, ErrValidation) {
		t.Fatalf("long name err = %v", err)
	}
	created, err := svc.Create(ctx, active.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	// Deactivating the owner kills the key immediately.
	inactive := false
	if _, err := userRepo.Update(ctx, active.ID, repository.UpdateUserInput{IsActive: &inactive}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.Authenticate(ctx, created.Key); !errors.Is(err, ErrInvalidApiKey) {
		t.Fatalf("deactivated owner err = %v", err)
	}
}
