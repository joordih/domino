package authserver_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/jordih/domino/internal/authserver"
)

func TestEnsureRunningEmbedded(t *testing.T) {
	dir := t.TempDir()
	cfg := authserver.DefaultConfig()
	cfg.Addr = "127.0.0.1:0"
	cfg.PublicBaseURL = ""
	cfg.SessionDir = dir
	ctx := context.Background()
	ms, err := authserver.EnsureRunning(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !ms.Owned() {
		t.Fatal("expected owned server")
	}
	url := ms.BaseURL()
	if url == "" {
		t.Fatal("empty base url")
	}
	resp, err := http.Get(url + "/api/auth/status")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	ms2, err := authserver.EnsureRunning(ctx, authserver.Config{
		Addr:           cfg.Addr,
		PublicBaseURL:  url,
		SessionDir:     dir,
		ClaudeClientID: cfg.ClaudeClientID,
		CodexClientID:  cfg.CodexClientID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if ms2.Owned() {
		t.Fatal("expected reuse of existing server")
	}
	stopCtx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	ms.Stop(stopCtx)
}
