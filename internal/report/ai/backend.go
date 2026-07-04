package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/jordih/domino/internal/auth"
)

type Backend struct {
	Server   string
	Provider string
	Model    string
}

func (b *Backend) Name() string { return "backend" }

func (b *Backend) AuthStatus(ctx context.Context) (string, bool) {
	if b.Provider != "" && auth.Has(b.Provider) {
		return b.Provider + " linked", true
	}
	if auth.Has("claude") {
		return "claude linked", true
	}
	if auth.Has("codex") {
		return "codex linked", true
	}
	return "not linked", false
}

func (b *Backend) Generate(ctx context.Context, in Input) (string, error) {
	provider := b.Provider
	if provider == "" || provider == "auto" {
		if auth.Has("claude") {
			provider = "claude"
		} else if auth.Has("codex") {
			provider = "codex"
		} else {
			return "", fmt.Errorf("not logged in; run: domino auth login claude|codex")
		}
	}
	if !auth.Has(provider) {
		return "", fmt.Errorf("%s not linked; run: domino auth login %s", provider, provider)
	}
	server, token, ok := auth.Token(provider)
	if !ok {
		return "", fmt.Errorf("no domino auth token for %s; run: domino auth login %s", provider, provider)
	}
	if b.Server != "" {
		server = b.Server
	}
	ms, serverURL, err := auth.EnsureServer(ctx, server)
	if err != nil {
		return "", fmt.Errorf("auth server: %w", err)
	}
	defer ms.Stop(ctx)
	server = serverURL
	payload := map[string]string{"prompt": BuildPrompt(in), "provider": provider}
	if b.Model != "" {
		payload["model"] = b.Model
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(server, "/")+"/api/v1/generate", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("backend generate %d: %s", resp.StatusCode, string(raw))
	}
	var out struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", err
	}
	if strings.TrimSpace(out.Text) == "" {
		return "", fmt.Errorf("empty backend response")
	}
	return out.Text, nil
}
