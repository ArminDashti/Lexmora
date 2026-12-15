package service

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/ArminDashti/lexmora-api/internal/repository"
	_ "modernc.org/sqlite"
)

func TestBuildInstructionKeyNaming(t *testing.T) {
	cases := []struct {
		req  CreateInstructionRequest
		want string
	}{
		{CreateInstructionRequest{Operation: "translate", Direction: "en-fa", Mode: "general"}, "translate-english-persian-general"},
		{CreateInstructionRequest{Operation: "translate", Direction: "persian-english", Mode: "scientific", Topic: "aerospace"}, "translate-persian-english-scientific-aerospace"},
		{CreateInstructionRequest{Operation: "simplify"}, "simplify-english-english"},
		{CreateInstructionRequest{Operation: "refine", Style: "formal"}, "refine-english-english-formal"},
		{CreateInstructionRequest{Operation: "compare", Language: "fa"}, "compare-persian-persian"},
		{CreateInstructionRequest{Operation: "grammar", Language: "en"}, "grammar-english-english"},
	}
	for _, tc := range cases {
		got, err := buildInstructionKey(tc.req)
		if err != nil {
			t.Fatalf("%+v: %v", tc.req, err)
		}
		if got != tc.want {
			t.Fatalf("got %q want %q", got, tc.want)
		}
	}
}

func TestNormalizeDirectionAliases(t *testing.T) {
	if normalizeDirection("en-fa") != "english-persian" {
		t.Fatal("en-fa alias")
	}
	if normalizeDirection("fa-en") != "persian-english" {
		t.Fatal("fa-en alias")
	}
}

func TestEnsureDefaultsUpgradesPreviousDefaultsPreservesCustom(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(ctx, `CREATE TABLE instructions (
		key TEXT PRIMARY KEY, content TEXT NOT NULL DEFAULT '',
		updated_at DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f', 'now')))`); err != nil {
		t.Fatal(err)
	}
	svc := NewInstructionService(repository.NewInstructionRepository(db))

	seed := map[string]string{
		"translate-english-persian-general":            previousDefaultV1("translate-english-persian-general"),
		"translate-english-persian-scientific-physics": previousDefaultV1("translate-english-persian-scientific-physics"),
		"simplify-english-english":                     "MY CUSTOM PROMPT",
	}
	for k, v := range seed {
		if _, err := svc.Update(ctx, k, v); err != nil {
			t.Fatalf("seed %s: %v", k, err)
		}
	}
	if err := svc.EnsureDefaults(ctx); err != nil {
		t.Fatalf("EnsureDefaults: %v", err)
	}
	for _, k := range []string{"translate-english-persian-general", "translate-english-persian-scientific-physics"} {
		got, err := svc.Get(ctx, k)
		if err != nil {
			t.Fatalf("get %s: %v", k, err)
		}
		if got.Content != defaultInstructionContent(k) {
			t.Fatalf("%s did not upgrade to current default", k)
		}
	}
	if !strings.Contains(defaultInstructionContent("translate-english-persian-general"), "Keep numbers, dates, names, URLs") {
		t.Fatal("general default missing preservation rules")
	}
	got, err := svc.Get(ctx, "simplify-english-english")
	if err != nil {
		t.Fatal(err)
	}
	if got.Content != "MY CUSTOM PROMPT" {
		t.Fatalf("customized prompt was overwritten: %q", got.Content)
	}
}
