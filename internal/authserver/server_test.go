package authserver_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/jordih/domino/internal/authserver"
)

func TestServerGenerateRequiresAuth(t *testing.T) {
	dir := t.TempDir()
	cfg := authserver.DefaultConfig()
	cfg.SessionDir = dir
	srv, err := authserver.NewServer(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	body, _ := json.Marshal(map[string]string{"prompt": "hello"})
	resp, err := http.Post(ts.URL+"/api/v1/generate", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestServerPollMissingSession(t *testing.T) {
	dir := t.TempDir()
	cfg := authserver.DefaultConfig()
	cfg.SessionDir = dir
	srv, err := authserver.NewServer(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	resp, err := http.Get(ts.URL + "/api/auth/claude/poll?session_id=missing")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestServerGenerateWithStoredSession(t *testing.T) {
	dir := t.TempDir()
	cfg := authserver.DefaultConfig()
	cfg.SessionDir = dir
	store, err := authserver.NewSessionStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	token := "dom_unit"
	if err := store.SaveStored(&authserver.StoredSession{
		Provider:    "claude",
		DominoToken: token,
		Tokens: authserver.ProviderTokens{
			AccessToken: "fake",
			ExpiresAt:   time.Now().Add(time.Hour),
		},
	}); err != nil {
		t.Fatal(err)
	}
	srv, err := authserver.NewServer(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	payload, _ := json.Marshal(map[string]string{"prompt": "test"})
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/generate", bytes.NewReader(payload))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		t.Fatal("expected upstream failure with fake token")
	}
	_ = filepath.Base(dir)
}
