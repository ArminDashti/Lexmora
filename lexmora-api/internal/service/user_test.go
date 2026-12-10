package service

import (
	"errors"
	"testing"
)

func TestNormalizeEmail(t *testing.T) {
	got, err := normalizeEmail("  Admin@Lexmora.Local ")
	if err != nil {
		t.Fatalf("normalizeEmail: %v", err)
	}
	if got != "admin@lexmora.local" {
		t.Fatalf("got %q", got)
	}
	for _, bad := range []string{"", "no-at-sign", "a@b@c", "Name <a@b.local>"} {
		if _, err := normalizeEmail(bad); !errors.Is(err, ErrValidation) {
			t.Fatalf("expected ErrValidation for %q, got %v", bad, err)
		}
	}
}

func TestNormalizeRoleAndPassword(t *testing.T) {
	if role, err := normalizeRole(" ADMIN "); err != nil || role != "admin" {
		t.Fatalf("role = %q err=%v", role, err)
	}
	if _, err := normalizeRole("superuser"); !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
	if err := validatePassword("short"); !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
	if err := validatePassword("admin@lexmora.local"); err != nil {
		t.Fatalf("valid password rejected: %v", err)
	}
}
