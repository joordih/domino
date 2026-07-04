package authserver

import (
	"bufio"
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
	codexDeviceUserCodeURL     = "https://auth.openai.com/api/accounts/deviceauth/usercode"
	codexDeviceTokenURL        = "https://auth.openai.com/api/accounts/deviceauth/token"
	CodexDeviceVerificationURL = "https://auth.openai.com/codex/device"
	codexOAuthTokenURL         = "https://auth.openai.com/oauth/token"
	codexDeviceRedirectURI     = "https://auth.openai.com/deviceauth/callback"
)

type codexUserCodeResp struct {
	DeviceAuthID string          `json:"device_auth_id"`
	UserCode     string          `json:"user_code"`
	UserCodeAlt  string          `json:"usercode"`
	Interval     json.RawMessage `json:"interval"`
}

type codexDeviceTokenResp struct {
	AuthorizationCode string `json:"authorization_code"`
	CodeVerifier      string `json:"code_verifier"`
}

type codexOAuthResp struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

func StartCodexDevice(ctx context.Context, clientID string) (deviceAuthID, userCode string, poll time.Duration, err error) {
	body, _ := json.Marshal(map[string]string{"client_id": clientID})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, codexDeviceUserCodeURL, bytes.NewReader(body))
	if err != nil {
		return "", "", 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", "", 0, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", "", 0, fmt.Errorf("codex device start %d: %s", resp.StatusCode, string(raw))
	}
	var parsed codexUserCodeResp
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", "", 0, err
	}
	code := strings.TrimSpace(parsed.UserCode)
	if code == "" {
		code = strings.TrimSpace(parsed.UserCodeAlt)
	}
	return parsed.DeviceAuthID, code, 5 * time.Second, nil
}

func PollCodexDevice(ctx context.Context, deviceAuthID, userCode string, interval time.Duration, clientID string) (ProviderTokens, error) {
	deadline := time.Now().Add(15 * time.Minute)
	for {
		if time.Now().After(deadline) {
			return ProviderTokens{}, fmt.Errorf("codex device auth timed out")
		}
		body, _ := json.Marshal(map[string]string{
			"device_auth_id": deviceAuthID,
			"user_code":      userCode,
		})
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, codexDeviceTokenURL, bytes.NewReader(body))
		if err != nil {
			return ProviderTokens{}, err
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return ProviderTokens{}, err
		}
		raw, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusNotFound {
			select {
			case <-ctx.Done():
				return ProviderTokens{}, ctx.Err()
			case <-time.After(interval):
				continue
			}
		}
		if resp.StatusCode >= 300 {
			return ProviderTokens{}, fmt.Errorf("codex device poll %d: %s", resp.StatusCode, string(raw))
		}
		var dt codexDeviceTokenResp
		if err := json.Unmarshal(raw, &dt); err != nil {
			return ProviderTokens{}, err
		}
		return ExchangeCodexCode(ctx, dt.AuthorizationCode, dt.CodeVerifier, clientID)
	}
}

func ExchangeCodexCode(ctx context.Context, code, verifier, clientID string) (ProviderTokens, error) {
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", codexDeviceRedirectURI)
	form.Set("client_id", clientID)
	form.Set("code_verifier", verifier)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, codexOAuthTokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return ProviderTokens{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return ProviderTokens{}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return ProviderTokens{}, fmt.Errorf("codex oauth %d: %s", resp.StatusCode, string(raw))
	}
	var tr codexOAuthResp
	if err := json.Unmarshal(raw, &tr); err != nil {
		return ProviderTokens{}, err
	}
	return ProviderTokens{
		AccessToken:  tr.AccessToken,
		RefreshToken: tr.RefreshToken,
		ExpiresAt:    time.Now().Add(time.Duration(tr.ExpiresIn) * time.Second),
		AccountID:    chatGPTAccountID(tr.AccessToken),
	}, nil
}

func RefreshCodexToken(ctx context.Context, refresh, clientID string) (ProviderTokens, error) {
	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("refresh_token", refresh)
	form.Set("client_id", clientID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, codexOAuthTokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return ProviderTokens{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return ProviderTokens{}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return ProviderTokens{}, fmt.Errorf("codex refresh %d: %s", resp.StatusCode, string(raw))
	}
	var tr codexOAuthResp
	if err := json.Unmarshal(raw, &tr); err != nil {
		return ProviderTokens{}, err
	}
	out := ProviderTokens{
		AccessToken: tr.AccessToken,
		ExpiresAt:   time.Now().Add(time.Duration(tr.ExpiresIn) * time.Second),
		AccountID:   chatGPTAccountID(tr.AccessToken),
	}
	if tr.RefreshToken != "" {
		out.RefreshToken = tr.RefreshToken
	} else {
		out.RefreshToken = refresh
	}
	return out, nil
}

func ensureCodexToken(ctx context.Context, tokens ProviderTokens, clientID string) (ProviderTokens, error) {
	if tokens.AccessToken != "" && time.Now().Before(tokens.ExpiresAt.Add(-time.Minute)) {
		return tokens, nil
	}
	if tokens.RefreshToken == "" {
		return tokens, fmt.Errorf("codex token expired and no refresh token")
	}
	return RefreshCodexToken(ctx, tokens.RefreshToken, clientID)
}

func CodexGenerate(ctx context.Context, tokens ProviderTokens, model, prompt, clientID string) (string, error) {
	tokens, err := ensureCodexToken(ctx, tokens, clientID)
	if err != nil {
		return "", err
	}
	payload := map[string]any{
		"model": model,
		"input": []map[string]any{
			{
				"role":    "user",
				"content": []map[string]string{{"type": "input_text", "text": prompt}},
			},
		},
		"store":  false,
		"stream": true,
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://chatgpt.com/backend-api/codex/responses", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+tokens.AccessToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	if tokens.AccountID != "" {
		req.Header.Set("ChatGPT-Account-ID", tokens.AccountID)
	}
	req.Header.Set("OpenAI-Beta", "responses=experimental")
	req.Header.Set("originator", "domino")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("codex generate %d: %s", resp.StatusCode, string(raw))
	}
	return parseCodexStream(resp.Body)
}

func parseCodexStream(r io.Reader) (string, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	var deltas strings.Builder
	var final string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "" || data == "[DONE]" {
			continue
		}
		var evt struct {
			Type     string          `json:"type"`
			Delta    string          `json:"delta"`
			Response json.RawMessage `json:"response"`
		}
		if err := json.Unmarshal([]byte(data), &evt); err != nil {
			continue
		}
		switch {
		case evt.Type == "response.output_text.delta":
			deltas.WriteString(evt.Delta)
		case evt.Type == "response.completed" && len(evt.Response) > 0:
			if text, err := parseCodexResponseBody(evt.Response); err == nil {
				final = text
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	if deltas.Len() > 0 {
		return deltas.String(), nil
	}
	if strings.TrimSpace(final) != "" {
		return final, nil
	}
	return "", fmt.Errorf("empty codex response")
}

func parseCodexResponseBody(raw []byte) (string, error) {
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		return "", err
	}
	if v, ok := obj["output_text"].(string); ok && strings.TrimSpace(v) != "" {
		return v, nil
	}
	if output, ok := obj["output"].([]any); ok {
		var parts []string
		for _, item := range output {
			m, ok := item.(map[string]any)
			if !ok {
				continue
			}
			if content, ok := m["content"].([]any); ok {
				for _, c := range content {
					cm, ok := c.(map[string]any)
					if !ok {
						continue
					}
					if t, ok := cm["text"].(string); ok && t != "" {
						parts = append(parts, t)
					}
				}
			}
		}
		if len(parts) > 0 {
			return strings.Join(parts, ""), nil
		}
	}
	return "", fmt.Errorf("empty codex response")
}
