package authserver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	claudeAuthorizeURL    = "https://claude.ai/oauth/authorize"
	claudeTokenURL        = "https://platform.claude.com/v1/oauth/token"
	claudeDefaultRedirect = "https://platform.claude.com/oauth/code/callback"
	claudeScopes          = "user:profile user:inference user:sessions:claude_code user:mcp_servers user:file_upload"
)

func ClaudeRedirectURI(cfg Config) string {
	if cfg.ClaudeRedirectURI != "" {
		return cfg.ClaudeRedirectURI
	}
	return claudeDefaultRedirect
}

type claudeTokenReq struct {
	GrantType    string `json:"grant_type"`
	Code         string `json:"code"`
	RedirectURI  string `json:"redirect_uri"`
	ClientID     string `json:"client_id"`
	CodeVerifier string `json:"code_verifier"`
	State        string `json:"state"`
}

type claudeTokenResp struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

func ClaudeAuthURL(pkce PKCE, clientID, redirectURI string) string {
	q := url.Values{}
	q.Set("code", "true")
	q.Set("client_id", clientID)
	q.Set("response_type", "code")
	q.Set("redirect_uri", redirectURI)
	q.Set("scope", claudeScopes)
	q.Set("code_challenge", pkce.Challenge)
	q.Set("code_challenge_method", "S256")
	q.Set("state", pkce.State)
	return claudeAuthorizeURL + "?" + q.Encode()
}

func ParseClaudeAuthCode(input string) string {
	input = strings.TrimSpace(input)
	if strings.Contains(input, "code=") {
		if u, err := url.Parse(input); err == nil {
			if c := u.Query().Get("code"); c != "" {
				return strings.SplitN(c, "#", 2)[0]
			}
		}
	}
	return strings.SplitN(input, "#", 2)[0]
}

func ExchangeClaudeCode(ctx context.Context, code, redirectURI string, pkce PKCE, clientID string) (ProviderTokens, error) {
	body, err := json.Marshal(claudeTokenReq{
		GrantType:    "authorization_code",
		Code:         code,
		RedirectURI:  redirectURI,
		ClientID:     clientID,
		CodeVerifier: pkce.Verifier,
		State:        pkce.State,
	})
	if err != nil {
		return ProviderTokens{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, claudeTokenURL, bytes.NewReader(body))
	if err != nil {
		return ProviderTokens{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "anthropic")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return ProviderTokens{}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return ProviderTokens{}, fmt.Errorf("claude token exchange %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var tr claudeTokenResp
	if err := json.Unmarshal(raw, &tr); err != nil {
		return ProviderTokens{}, err
	}
	return ProviderTokens{
		AccessToken:  tr.AccessToken,
		RefreshToken: tr.RefreshToken,
		ExpiresAt:    time.Now().Add(time.Duration(tr.ExpiresIn) * time.Second),
	}, nil
}

func RefreshClaudeToken(ctx context.Context, refresh, clientID string) (ProviderTokens, error) {
	body, err := json.Marshal(map[string]string{
		"grant_type":    "refresh_token",
		"refresh_token": refresh,
		"client_id":     clientID,
	})
	if err != nil {
		return ProviderTokens{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, claudeTokenURL, bytes.NewReader(body))
	if err != nil {
		return ProviderTokens{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "anthropic")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return ProviderTokens{}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return ProviderTokens{}, fmt.Errorf("claude refresh %d: %s", resp.StatusCode, string(raw))
	}
	var tr claudeTokenResp
	if err := json.Unmarshal(raw, &tr); err != nil {
		return ProviderTokens{}, err
	}
	out := ProviderTokens{AccessToken: tr.AccessToken, ExpiresAt: time.Now().Add(time.Duration(tr.ExpiresIn) * time.Second)}
	if tr.RefreshToken != "" {
		out.RefreshToken = tr.RefreshToken
	} else {
		out.RefreshToken = refresh
	}
	return out, nil
}

func ClaudeGenerate(ctx context.Context, tokens ProviderTokens, model, prompt, clientID string) (string, error) {
	tokens, err := ensureClaudeToken(ctx, tokens, clientID)
	if err != nil {
		return "", err
	}
	payload := map[string]any{
		"model":      model,
		"max_tokens": 4096,
		"messages":   []map[string]string{{"role": "user", "content": prompt}},
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.anthropic.com/v1/messages", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+tokens.AccessToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("anthropic-beta", "oauth-2025-04-20")
	req.Header.Set("anthropic-version", "2023-06-01")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("claude generate %d: %s", resp.StatusCode, string(raw))
	}
	var out struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", err
	}
	var parts []string
	for _, c := range out.Content {
		if c.Text != "" {
			parts = append(parts, c.Text)
		}
	}
	if len(parts) == 0 {
		return "", fmt.Errorf("empty claude response")
	}
	return strings.Join(parts, "\n"), nil
}

func ensureClaudeToken(ctx context.Context, tokens ProviderTokens, clientID string) (ProviderTokens, error) {
	if tokens.AccessToken != "" && time.Now().Before(tokens.ExpiresAt.Add(-time.Minute)) {
		return tokens, nil
	}
	if tokens.RefreshToken == "" {
		return tokens, fmt.Errorf("claude token expired and no refresh token")
	}
	return RefreshClaudeToken(ctx, tokens.RefreshToken, clientID)
}
