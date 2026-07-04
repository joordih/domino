package authserver

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const OAuthSuccessHTML = "<html><body><h1>Login correcto</h1><p>Puedes cerrar esta ventana y volver al terminal.</p></body></html>"

type Server struct {
	cfg   Config
	store *SessionStore
	mux   *http.ServeMux
}

func NewServer(cfg Config) (*Server, error) {
	if cfg.PublicBaseURL == "" {
		cfg.PublicBaseURL = DefaultPublicURL()
	}
	store, err := NewSessionStore(cfg.SessionDir)
	if err != nil {
		return nil, err
	}
	s := &Server{cfg: cfg, store: store, mux: http.NewServeMux()}
	s.routes()
	return s, nil
}

func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) routes() {
	s.mux.HandleFunc("POST /api/auth/claude/start", s.handleClaudeStart)
	s.mux.HandleFunc("GET /api/auth/claude/poll", s.handlePoll)
	s.mux.HandleFunc("GET /api/auth/codex/poll", s.handlePoll)
	s.mux.HandleFunc("GET /auth/claude/callback", s.handleClaudeCallback)
	s.mux.HandleFunc("POST /api/auth/claude/code", s.handleClaudeCode)
	s.mux.HandleFunc("POST /api/auth/codex/start", s.handleCodexStart)
	s.mux.HandleFunc("POST /api/v1/generate", s.handleGenerate)
	s.mux.HandleFunc("GET /api/auth/status", s.handleStatus)
	s.mux.HandleFunc("POST /api/auth/logout", s.handleLogout)
}

type startResp struct {
	SessionID       string `json:"session_id"`
	AuthURL         string `json:"auth_url,omitempty"`
	VerificationURL string `json:"verification_url,omitempty"`
	UserCode        string `json:"user_code,omitempty"`
	PollInterval    int    `json:"poll_interval"`
}

type pollResp struct {
	Status      string `json:"status"`
	Message     string `json:"message,omitempty"`
	DominoToken string `json:"domino_token,omitempty"`
	Provider    string `json:"provider,omitempty"`
	ExpiresAt   string `json:"expires_at,omitempty"`
}

func (s *Server) handleClaudeStart(w http.ResponseWriter, r *http.Request) {
	var in struct {
		RedirectURI string `json:"redirect_uri"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	pkce, err := NewPKCE()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	id, err := NewSessionID()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	redirect := strings.TrimSpace(in.RedirectURI)
	if redirect == "" {
		redirect = ClaudeRedirectURI(s.cfg)
	}
	authURL := ClaudeAuthURL(pkce, s.cfg.ClaudeClientID, redirect)
	flow := &FlowSession{
		ID:           id,
		Provider:     "claude",
		Status:       StatusPending,
		State:        pkce.State,
		CodeVerifier: pkce.Verifier,
		RedirectURI:  redirect,
		AuthURL:      authURL,
		PollInterval: DefaultPollInterval,
		CreatedAt:    time.Now().UTC(),
	}
	if err := s.store.SaveFlow(flow); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, startResp{SessionID: id, AuthURL: authURL, PollInterval: DefaultPollInterval})
}

func (s *Server) handleCodexStart(w http.ResponseWriter, r *http.Request) {
	deviceAuthID, userCode, interval, err := StartCodexDevice(r.Context(), s.cfg.CodexClientID)
	if err != nil {
		http.Error(w, err.Error(), 502)
		return
	}
	id, err := NewSessionID()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	flow := &FlowSession{
		ID:              id,
		Provider:        "codex",
		Status:          StatusPending,
		VerificationURL: CodexDeviceVerificationURL,
		UserCode:        userCode,
		DeviceAuthID:    deviceAuthID,
		PollInterval:    int(interval.Seconds()),
		CreatedAt:       time.Now().UTC(),
	}
	if err := s.store.SaveFlow(flow); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	go s.completeCodexLogin(id, deviceAuthID, userCode, interval)
	writeJSON(w, startResp{
		SessionID:       id,
		VerificationURL: CodexDeviceVerificationURL,
		UserCode:        userCode,
		PollInterval:    int(interval.Seconds()),
	})
}

func (s *Server) completeCodexLogin(id, deviceAuthID, userCode string, interval time.Duration) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	tokens, err := PollCodexDevice(ctx, deviceAuthID, userCode, interval, s.cfg.CodexClientID)
	flow, loadErr := s.store.GetFlow(id)
	if loadErr != nil {
		return
	}
	if err != nil {
		flow.Status = StatusError
		flow.Message = err.Error()
		_ = s.store.SaveFlow(flow)
		return
	}
	if err := s.finishFlow(flow, tokens); err != nil {
		flow.Status = StatusError
		flow.Message = err.Error()
		_ = s.store.SaveFlow(flow)
	}
}

func (s *Server) finishFlow(flow *FlowSession, tokens ProviderTokens) error {
	dominoToken, err := NewDominoToken()
	if err != nil {
		return err
	}
	flow.Status = StatusComplete
	flow.DominoToken = dominoToken
	flow.Tokens = tokens
	if err := s.store.SaveFlow(flow); err != nil {
		return err
	}
	return s.store.SaveStored(&StoredSession{
		Provider:    flow.Provider,
		DominoToken: dominoToken,
		Tokens:      tokens,
	})
}

func (s *Server) handlePoll(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("session_id")
	if id == "" {
		http.Error(w, "session_id required", 400)
		return
	}
	flow, err := s.store.GetFlow(id)
	if err != nil {
		http.Error(w, "session not found", 404)
		return
	}
	writeJSON(w, pollResp{
		Status:      flow.Status,
		Message:     flow.Message,
		DominoToken: flow.DominoToken,
		Provider:    flow.Provider,
		ExpiresAt:   formatExpires(flow.Tokens.ExpiresAt),
	})
}

func claudeFlowRedirect(flow *FlowSession, cfg Config) string {
	if flow.RedirectURI != "" {
		return flow.RedirectURI
	}
	return ClaudeRedirectURI(cfg)
}

func (s *Server) handleClaudeCallback(w http.ResponseWriter, r *http.Request) {
	code := ParseClaudeAuthCode(r.URL.Query().Get("code"))
	state := r.URL.Query().Get("state")
	if code == "" {
		http.Error(w, "missing code", 400)
		return
	}
	flow, err := s.findClaudeFlowByState(state)
	if err != nil {
		http.Error(w, "invalid session", 400)
		return
	}
	if err := s.exchangeClaudeFlow(r.Context(), flow, code); err != nil {
		http.Error(w, err.Error(), 502)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(OAuthSuccessHTML))
}

func (s *Server) handleClaudeCode(w http.ResponseWriter, r *http.Request) {
	var in struct {
		SessionID string `json:"session_id"`
		Code      string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	flow, err := s.store.GetFlow(in.SessionID)
	if err != nil || flow.Provider != "claude" {
		http.Error(w, "invalid session", 400)
		return
	}
	if err := s.exchangeClaudeFlow(r.Context(), flow, ParseClaudeAuthCode(in.Code)); err != nil {
		http.Error(w, err.Error(), 502)
		return
	}
	writeJSON(w, pollResp{
		Status:      StatusComplete,
		DominoToken: flow.DominoToken,
		Provider:    "claude",
		ExpiresAt:   formatExpires(flow.Tokens.ExpiresAt),
	})
}

func (s *Server) exchangeClaudeFlow(ctx context.Context, flow *FlowSession, code string) error {
	redirect := claudeFlowRedirect(flow, s.cfg)
	pkce := PKCE{Verifier: flow.CodeVerifier, State: flow.State}
	tokens, err := ExchangeClaudeCode(ctx, code, redirect, pkce, s.cfg.ClaudeClientID)
	if err != nil {
		flow.Status = StatusError
		flow.Message = err.Error()
		_ = s.store.SaveFlow(flow)
		return err
	}
	return s.finishFlow(flow, tokens)
}

func (s *Server) findClaudeFlowByState(state string) (*FlowSession, error) {
	dir := s.store.dir
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), "flow_") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		var flow FlowSession
		if json.Unmarshal(data, &flow) != nil {
			continue
		}
		if flow.Provider == "claude" && flow.State == state {
			return &flow, nil
		}
	}
	return nil, fmt.Errorf("not found")
}

func (s *Server) handleGenerate(w http.ResponseWriter, r *http.Request) {
	auth := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if auth == "" {
		http.Error(w, "unauthorized", 401)
		return
	}
	var in struct {
		Prompt   string `json:"prompt"`
		Provider string `json:"provider"`
		Model    string `json:"model"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	st, err := s.store.GetByDominoToken(auth)
	if err != nil {
		http.Error(w, "invalid session", 401)
		return
	}
	provider := in.Provider
	if provider == "" {
		provider = st.Provider
	}
	model := in.Model
	if model == "" {
		if provider == "claude" {
			model = s.cfg.ClaudeModel
		} else {
			model = s.cfg.CodexModel
		}
	}
	var text string
	var refreshed ProviderTokens
	switch provider {
	case "claude":
		refreshed, err = ensureClaudeToken(r.Context(), st.Tokens, s.cfg.ClaudeClientID)
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		text, err = ClaudeGenerate(r.Context(), refreshed, model, in.Prompt, s.cfg.ClaudeClientID)
	case "codex":
		refreshed, err = ensureCodexToken(r.Context(), st.Tokens, s.cfg.CodexClientID)
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		text, err = CodexGenerate(r.Context(), refreshed, model, in.Prompt, s.cfg.CodexClientID)
	default:
		http.Error(w, "unknown provider", 400)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), 502)
		return
	}
	if refreshed.AccessToken != "" && refreshed.AccessToken != st.Tokens.AccessToken {
		st.Tokens = refreshed
		_ = s.store.SaveStored(st)
	}
	writeJSON(w, map[string]string{"text": text})
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ListStored()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	type item struct {
		Provider string `json:"provider"`
		Linked   bool   `json:"linked"`
	}
	seen := map[string]bool{}
	var out []item
	for _, st := range list {
		if seen[st.Provider] {
			continue
		}
		seen[st.Provider] = true
		out = append(out, item{Provider: st.Provider, Linked: true})
	}
	writeJSON(w, out)
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Provider string `json:"provider"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	if in.Provider == "" {
		http.Error(w, "provider required", 400)
		return
	}
	list, _ := s.store.ListStored()
	for _, st := range list {
		if st.Provider == in.Provider {
			_ = s.store.DeleteDominoToken(st.DominoToken)
		}
	}
	w.WriteHeader(204)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func formatExpires(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}
