package auth

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/jordih/domino/internal/authserver"
)

const (
	oauthLoginTimeout = 5 * time.Minute
	loopbackCallback  = "/callback"
)

type StartResponse struct {
	SessionID       string `json:"session_id"`
	AuthURL         string `json:"auth_url"`
	VerificationURL string `json:"verification_url"`
	UserCode        string `json:"user_code"`
	PollInterval    int    `json:"poll_interval"`
}

type PollResponse struct {
	Status      string `json:"status"`
	Message     string `json:"message"`
	DominoToken string `json:"domino_token"`
	Provider    string `json:"provider"`
	ExpiresAt   string `json:"expires_at,omitempty"`
}

type Client struct {
	BaseURL string
	HTTP    *http.Client
}

func NewClient(baseURL string) *Client {
	if baseURL == "" {
		baseURL = DefaultServer()
	}
	return &Client{BaseURL: strings.TrimRight(baseURL, "/"), HTTP: http.DefaultClient}
}

func DefaultServer() string {
	if v := strings.TrimSpace(os.Getenv("DOMINO_AUTH_SERVER")); v != "" {
		return v
	}
	return authserver.DefaultPublicURL()
}

func (c *Client) Start(ctx context.Context, provider string) (StartResponse, error) {
	return c.start(ctx, provider, "")
}

func (c *Client) StartClaude(ctx context.Context, redirectURI string) (StartResponse, error) {
	return c.start(ctx, "claude", redirectURI)
}

func (c *Client) start(ctx context.Context, provider, redirectURI string) (StartResponse, error) {
	var body io.Reader
	if redirectURI != "" {
		raw, _ := json.Marshal(map[string]string{"redirect_uri": redirectURI})
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/api/auth/"+provider+"/start", body)
	if err != nil {
		return StartResponse{}, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return StartResponse{}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return StartResponse{}, fmt.Errorf("start %d: %s", resp.StatusCode, string(raw))
	}
	var out StartResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return StartResponse{}, err
	}
	return out, nil
}

func (c *Client) Poll(ctx context.Context, provider, sessionID string) (PollResponse, error) {
	url := fmt.Sprintf("%s/api/auth/%s/poll?session_id=%s", c.BaseURL, provider, sessionID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return PollResponse{}, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return PollResponse{}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return PollResponse{}, fmt.Errorf("poll %d: %s", resp.StatusCode, string(raw))
	}
	var out PollResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return PollResponse{}, err
	}
	return out, nil
}

func (c *Client) SubmitClaudeCode(ctx context.Context, sessionID, code string) (string, string, error) {
	body, _ := json.Marshal(map[string]string{"session_id": sessionID, "code": code})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/api/auth/claude/code", bytes.NewReader(body))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		msg := strings.TrimSpace(string(raw))
		if strings.Contains(msg, "429") {
			return "", "", fmt.Errorf("Claude limitó las peticiones OAuth; espera unos minutos e inténtalo de nuevo")
		}
		return "", "", fmt.Errorf("code exchange %d: %s", resp.StatusCode, msg)
	}
	var out PollResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", "", err
	}
	if out.Status != "complete" {
		if out.Message != "" {
			return "", "", fmt.Errorf("%s", out.Message)
		}
		return "", "", fmt.Errorf("login incompleto (status=%q)", out.Status)
	}
	if out.DominoToken == "" {
		return "", "", fmt.Errorf("login incompleto: no se recibió token de sesión")
	}
	return out.DominoToken, out.ExpiresAt, nil
}

func (c *Client) Wait(ctx context.Context, provider, sessionID string, interval time.Duration) (string, string, error) {
	if interval <= 0 {
		interval = authserver.DefaultPollInterval * time.Second
	}
	for {
		p, err := c.Poll(ctx, provider, sessionID)
		if err != nil {
			return "", "", err
		}
		switch p.Status {
		case "complete":
			return p.DominoToken, p.ExpiresAt, nil
		case "error":
			return "", "", fmt.Errorf("%s", p.Message)
		}
		select {
		case <-ctx.Done():
			return "", "", ctx.Err()
		case <-time.After(interval):
		}
	}
}

func (c *Client) Logout(ctx context.Context, provider string) error {
	body, _ := json.Marshal(map[string]string{"provider": provider})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/api/auth/logout", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("logout %d: %s", resp.StatusCode, string(raw))
	}
	return Clear(provider)
}

func LogoutProvider(ctx context.Context, server, provider string) error {
	ms, serverURL, err := EnsureServer(ctx, server)
	if err != nil {
		return Clear(provider)
	}
	defer ms.Stop(ctx)
	return NewClient(serverURL).Logout(ctx, provider)
}

func EnsureServer(ctx context.Context, server string) (*authserver.ManagedServer, string, error) {
	cfg := authserver.DefaultConfig()
	if server != "" {
		cfg.PublicBaseURL = strings.TrimRight(server, "/")
	}
	ms, err := authserver.EnsureRunning(ctx, cfg)
	if err != nil {
		return nil, "", err
	}
	return ms, ms.BaseURL(), nil
}

func Login(ctx context.Context, server, provider string) error {
	ms, serverURL, err := EnsureServer(ctx, server)
	if err != nil {
		return fmt.Errorf("auth server: %w", err)
	}
	defer ms.Stop(ctx)
	client := NewClient(serverURL)
	var token, expires string
	switch provider {
	case "claude":
		token, expires, err = loginClaude(ctx, client)
	case "codex":
		token, expires, err = loginCodex(ctx, client)
	default:
		return fmt.Errorf("provider desconocido: %s", provider)
	}
	if err != nil {
		return err
	}
	if token == "" {
		return fmt.Errorf("login incompleto: token vacío")
	}
	if err := SetToken(client.BaseURL, provider, token, expires); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "%s vinculado correctamente\n", provider)
	return nil
}

func loginCodex(ctx context.Context, client *Client) (string, string, error) {
	start, err := client.Start(ctx, "codex")
	if err != nil {
		return "", "", err
	}
	url := start.VerificationURL
	if url == "" {
		url = authserver.CodexDeviceVerificationURL
	}
	fmt.Fprintf(os.Stderr, "Visita %s e introduce el código: %s\n", url, start.UserCode)
	_ = openBrowser(url)
	interval := time.Duration(start.PollInterval) * time.Second
	return client.Wait(ctx, "codex", start.SessionID, interval)
}

func loginClaude(ctx context.Context, client *Client) (string, string, error) {
	lb, err := startLoopbackOAuth()
	if err != nil {
		return "", "", err
	}
	defer func() { _ = lb.close(context.Background()) }()

	start, err := client.StartClaude(ctx, lb.redirectURI)
	if err != nil {
		return "", "", err
	}
	if start.AuthURL != "" {
		fmt.Fprintf(os.Stderr, "Abre el enlace para iniciar sesión con Claude:\n%s\n", start.AuthURL)
		if err := openBrowser(start.AuthURL); err != nil {
			fmt.Fprintln(os.Stderr, "No se pudo abrir el navegador; copia y abre el enlace de arriba manualmente.")
		}
	}
	fmt.Fprintln(os.Stderr, "Tras autorizar en el navegador se completará automáticamente.")
	fmt.Fprintln(os.Stderr, "Si Claude te muestra un código, pégalo aquí y pulsa Enter:")
	fmt.Fprint(os.Stderr, "Código de autorización: ")

	code, err := waitForClaudeCode(ctx, lb.code)
	if err != nil {
		return "", "", err
	}
	return client.SubmitClaudeCode(ctx, start.SessionID, code)
}

func waitForClaudeCode(ctx context.Context, callback <-chan string) (string, error) {
	waitCtx, cancel := context.WithTimeout(ctx, oauthLoginTimeout)
	defer cancel()

	stdinCode := make(chan string, 1)
	go func() {
		if line, err := readLine(os.Stdin); err == nil {
			stdinCode <- line
		}
	}()

	var raw string
	select {
	case raw = <-callback:
	case raw = <-stdinCode:
	case <-waitCtx.Done():
		return "", fmt.Errorf("tiempo de espera agotado sin recibir el código")
	}
	code := authserver.ParseClaudeAuthCode(raw)
	if code == "" {
		return "", fmt.Errorf("código de autorización vacío")
	}
	return code, nil
}

func readLine(r io.Reader) (string, error) {
	line, err := bufio.NewReader(r).ReadString('\n')
	if err != nil && len(line) == 0 {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func openBrowser(url string) error {
	return browserCommand(url).Start()
}

func browserCommand(url string) *exec.Cmd {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		return exec.Command("open", url)
	default:
		return exec.Command("xdg-open", url)
	}
}
