package middleware

import "testing"

func TestParseAllowedOrigins(t *testing.T) {
	if got := parseAllowedOrigins(""); got != nil {
		t.Fatal("empty origins should return nil")
	}
	got := parseAllowedOrigins(" https://admin.example.com,https://ops.example.com ,, ")
	if !got["https://admin.example.com"] || !got["https://ops.example.com"] || len(got) != 2 {
		t.Fatalf("unexpected origins: %#v", got)
	}
	if !parseAllowedOrigins("*")["*"] {
		t.Fatal("wildcard origin should be retained")
	}
}
