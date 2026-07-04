package auth_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jordih/domino/internal/auth"
	"github.com/jordih/domino/internal/authserver"
)

func TestSubmitClaudeCodeRejectsBadCode(t *testing.T) {
	dir := t.TempDir()
	cfg := authserver.DefaultConfig()
	cfg.SessionDir = dir
	srv, err := authserver.NewServer(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	startResp, err := http.Post(ts.URL+"/api/auth/claude/start", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	var start auth.StartResponse
	_ = json.NewDecoder(startResp.Body).Decode(&start)
	startResp.Body.Close()

	client := auth.NewClient(ts.URL)
	_, _, err = client.SubmitClaudeCode(context.Background(), start.SessionID, "bad-code")
	if err == nil {
		t.Fatal("expected error for invalid code")
	}
}

func TestSubmitClaudeCodeRejectsEmptyToken(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "complete"})
	}))
	defer ts.Close()

	client := auth.NewClient(ts.URL)
	_, _, err := client.SubmitClaudeCode(context.Background(), "sess", "code")
	if err == nil {
		t.Fatal("expected error for empty domino token")
	}
}
