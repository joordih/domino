package auth_test

import (
	"testing"

	"github.com/jordih/domino/internal/auth"
)

func TestStoreRoundTrip(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	if err := auth.SetToken("http://127.0.0.1:8787", "claude", "dom_tok", "2026-01-01T00:00:00Z"); err != nil {
		t.Fatal(err)
	}
	if !auth.Has("claude") {
		t.Fatal("expected claude linked")
	}
	server, tok, ok := auth.Token("claude")
	if !ok || tok != "dom_tok" || server == "" {
		t.Fatalf("token lookup failed: %q %q %v", server, tok, ok)
	}
	if err := auth.Clear("claude"); err != nil {
		t.Fatal(err)
	}
	if auth.Has("claude") {
		t.Fatal("expected cleared")
	}
}
