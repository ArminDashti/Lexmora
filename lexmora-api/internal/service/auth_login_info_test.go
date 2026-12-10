package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/ArminDashti/lexmora-api/internal/domain"
	"github.com/ArminDashti/lexmora-api/internal/repository"
	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

const loginInfoSchema = `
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
	CREATE TABLE user_login_history (
		id TEXT PRIMARY KEY,
		user_id TEXT REFERENCES users(id) ON DELETE SET NULL,
		ip_address TEXT NOT NULL DEFAULT '',
		user_agent TEXT NOT NULL DEFAULT '',
		auth_provider TEXT NOT NULL DEFAULT '',
		successful INTEGER NOT NULL DEFAULT 1 CHECK (successful IN (0, 1)),
		created_at DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f', 'now')));
	CREATE INDEX idx_user_login_history_user_created ON user_login_history(user_id, created_at DESC);`

func TestLoginRecordsIPAndUserAgent(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", ":memory:?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(ctx, loginInfoSchema); err != nil {
		t.Fatal(err)
	}

	userRepo := repository.NewUserRepository(db)
	hash, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	user, err := userRepo.Create(ctx, repository.CreateUserInput{
		Username: "armin@lexmora.local", Email: "armin@lexmora.local",
		FirstName: "Armin", LastName: "Dashti", Role: domain.RoleUser,
		IsActive: true, PasswordHash: string(hash),
	})
	if err != nil {
		t.Fatal(err)
	}

	auth := NewAuthService(userRepo, "test-secret")
	info := LoginInfo{IPAddress: "203.0.113.7", UserAgent: "Mozilla/5.0 (X11; Linux x86_64)"}

	if _, err := auth.Login(ctx, user.Email, "wrong-password", info); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("wrong password: err=%v", err)
	}
	got, err := userRepo.GetByID(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.LoginCount != 0 || got.LastLoginIP != "" || got.LastLoginAt != nil {
		t.Fatalf("failed attempt must not touch snapshot: %+v", got)
	}

	if _, err := auth.Login(ctx, user.Email, "password123", info); err != nil {
		t.Fatalf("login: %v", err)
	}
	got, err = userRepo.GetByID(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.LastLoginIP != "203.0.113.7" || got.LastLoginUserAgent != info.UserAgent || got.LoginCount != 1 || got.LastLoginAt == nil {
		t.Fatalf("snapshot after login: %+v", got)
	}

	records, err := userRepo.ListLoginHistory(ctx, user.ID, 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 {
		t.Fatalf("history rows = %d, want 2 (failure + success)", len(records))
	}
	if !records[0].Successful || records[0].IPAddress != "203.0.113.7" || records[0].AuthProvider != domain.AuthProviderPassword {
		t.Fatalf("newest record should be the successful login: %+v", records[0])
	}
	if records[1].Successful {
		t.Fatalf("oldest record should be the failed attempt: %+v", records[1])
	}
}

func TestNormalizeLoginInfo(t *testing.T) {
	got := normalizeLoginInfo(LoginInfo{IPAddress: " 2001:0db8:0000:0000:0000:ff00:0042:8329 ", UserAgent: "Agent\r\nX"})
	if got.IPAddress != "2001:db8::ff00:42:8329" {
		t.Fatalf("ip = %q", got.IPAddress)
	}
	if got.UserAgent != "AgentX" {
		t.Fatalf("user agent = %q", got.UserAgent)
	}
	if got := normalizeLoginInfo(LoginInfo{IPAddress: "999.1.1.1", UserAgent: strings.Repeat("a", 600)}); got.IPAddress != "" || len([]rune(got.UserAgent)) != maxUserAgentLength {
		t.Fatalf("normalize: %+v", got)
	}
}
