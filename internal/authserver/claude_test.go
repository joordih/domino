package authserver_test

import (
	"strings"
	"testing"

	"github.com/jordih/domino/internal/authserver"
)

func TestClaudeAuthURLUsesRegisteredRedirect(t *testing.T) {
	pkce := authserver.PKCE{Challenge: "abc123", State: "state456"}
	u := authserver.ClaudeAuthURL(pkce, "client-id", "https://platform.claude.com/oauth/code/callback")
	if !strings.Contains(u, "redirect_uri=https%3A%2F%2Fplatform.claude.com%2Foauth%2Fcode%2Fcallback") {
		t.Fatalf("missing redirect_uri: %s", u)
	}
	if !strings.Contains(u, "code=true") {
		t.Fatalf("missing code=true: %s", u)
	}
}

func TestClaudeAuthURLLoopbackMatchesClaudeCode(t *testing.T) {
	pkce := authserver.PKCE{Challenge: "abc123", State: "state456"}
	u := authserver.ClaudeAuthURL(pkce, "client-id", "http://localhost:54413/callback")
	if !strings.Contains(u, "code=true") {
		t.Fatalf("missing code=true: %s", u)
	}
	if !strings.Contains(u, "redirect_uri=http%3A%2F%2Flocalhost%3A54413%2Fcallback") {
		t.Fatalf("missing loopback redirect_uri: %s", u)
	}
	if !strings.Contains(u, "user%3Afile_upload") || !strings.Contains(u, "user%3Asessions%3Aclaude_code") {
		t.Fatalf("missing claude-code scopes: %s", u)
	}
}

func TestParseClaudeAuthCode(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"abc123", "abc123"},
		{"abc123#state456", "abc123"},
		{"https://platform.claude.com/oauth/code/callback?code=abc123&state=xyz", "abc123"},
		{"http://localhost:64878/callback?code=abc123&state=xyz", "abc123"},
	}
	for _, tc := range tests {
		if got := authserver.ParseClaudeAuthCode(tc.in); got != tc.want {
			t.Fatalf("ParseClaudeAuthCode(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
