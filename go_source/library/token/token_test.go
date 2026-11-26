package token

import (
	"testing"
)

func TestGenerateAndParse(t *testing.T) {
	s, err := Generate(123, "user")
	if err != nil {
		t.Fatalf("generate: %v", err)
	}

	claims, err := Parse(s)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if claims.UserID != 123 {
		t.Fatalf("userId: got %d, want 123", claims.UserID)
	}
	if claims.Role != "user" {
		t.Fatalf("role: got %s, want user", claims.Role)
	}
}

func TestParseInvalid(t *testing.T) {
	if _, err := Parse("bad.token.value"); err == nil {
		t.Fatal("expected error for invalid token")
	}
}

func TestParseEmpty(t *testing.T) {
	if _, err := Parse(""); err == nil {
		t.Fatal("expected error for empty token")
	}
}
