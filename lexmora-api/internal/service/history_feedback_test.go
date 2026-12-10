package service

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/ArminDashti/lexmora-api/internal/repository"
	"github.com/google/uuid"
	_ "modernc.org/sqlite"
)

func TestHistoryFeedback(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", ":memory:?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	schema := `
	CREATE TABLE users (id TEXT PRIMARY KEY, username TEXT NOT NULL, email TEXT NOT NULL DEFAULT '',
		first_name TEXT NOT NULL DEFAULT '', last_name TEXT NOT NULL DEFAULT '');
	CREATE TABLE history (id TEXT PRIMARY KEY, type TEXT NOT NULL, input_text TEXT NOT NULL,
		result_text TEXT NOT NULL, model TEXT NOT NULL, instruction_key TEXT NOT NULL, metadata TEXT,
		quiz_shown_count INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f', 'now')));
	CREATE TABLE history_reactions (
		history_id TEXT NOT NULL REFERENCES history(id) ON DELETE CASCADE,
		user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		value INTEGER NOT NULL CHECK (value IN (-1, 1)),
		created_at DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f', 'now')),
		updated_at DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f', 'now')),
		PRIMARY KEY (history_id, user_id));`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		t.Fatal(err)
	}

	historyID := uuid.New()
	authorID, otherID := uuid.New(), uuid.New()
	for _, stmt := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO users (id, username, first_name, last_name) VALUES (?, 'armin', 'Armin', 'Dashti')`, []any{authorID}},
		{`INSERT INTO users (id, username) VALUES (?, 'sara')`, []any{otherID}},
		{`INSERT INTO history (id, type, input_text, result_text, model, instruction_key) VALUES (?, 'en_fa', 'hi', 'سلام', 'm', 'k')`, []any{historyID}},
	} {
		if _, err := db.ExecContext(ctx, stmt.sql, stmt.args...); err != nil {
			t.Fatal(err)
		}
	}

	svc := NewHistoryService(repository.NewHistoryRepository(db))

	// Like, then like again (toggle off), then dislike.
	r, err := svc.React(ctx, historyID, authorID, 1)
	if err != nil || r.Likes != 1 || r.MyReaction != 1 {
		t.Fatalf("like: %+v err=%v", r, err)
	}
	r, err = svc.React(ctx, historyID, authorID, 1)
	if err != nil || r.Likes != 0 || r.MyReaction != 0 {
		t.Fatalf("toggle off: %+v err=%v", r, err)
	}
	r, err = svc.React(ctx, historyID, otherID, -1)
	if err != nil || r.Dislikes != 1 || r.MyReaction != -1 {
		t.Fatalf("dislike: %+v err=%v", r, err)
	}
	if _, err := svc.React(ctx, historyID, authorID, 2); !errors.Is(err, ErrValidation) {
		t.Fatalf("bad value: err=%v", err)
	}
	if _, err := svc.React(ctx, uuid.New(), authorID, 1); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("missing history: err=%v", err)
	}

	// History reads carry the viewer's reaction + counts.
	got, err := svc.Get(ctx, historyID.String(), &otherID)
	if err != nil || got.Dislikes != 1 || got.MyReaction != -1 {
		t.Fatalf("get: %+v err=%v", got, err)
	}
}
