package authserver

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Addr              string
	PublicBaseURL     string
	SessionDir        string
	ClaudeClientID    string
	ClaudeRedirectURI string
	CodexClientID     string
	ClaudeModel       string
	CodexModel        string
}

func DefaultConfig() Config {
	cfg := Config{
		Addr:           fmt.Sprintf(":%d", defaultAuthPort),
		PublicBaseURL:  DefaultPublicURL(),
		ClaudeClientID: "9d1c250a-e61b-44d9-88ed-5944d1962f5e",
		CodexClientID:  "app_EMoamEEZ73f0CkXaXp7hrann",
		ClaudeModel:    "claude-sonnet-4-5",
		CodexModel:     "gpt-5.4-mini",
	}
	if v := os.Getenv("DOMINO_AUTH_ADDR"); v != "" {
		cfg.Addr = v
	}
	if v := os.Getenv("DOMINO_AUTH_PUBLIC_URL"); v != "" {
		cfg.PublicBaseURL = v
	}
	if v := os.Getenv("DOMINO_AUTH_SESSION_DIR"); v != "" {
		cfg.SessionDir = v
	}
	if v := os.Getenv("DOMINO_CLAUDE_CLIENT_ID"); v != "" {
		cfg.ClaudeClientID = v
	}
	if v := os.Getenv("DOMINO_CLAUDE_REDIRECT_URI"); v != "" {
		cfg.ClaudeRedirectURI = v
	}
	if v := os.Getenv("DOMINO_CODEX_CLIENT_ID"); v != "" {
		cfg.CodexClientID = v
	}
	if v := os.Getenv("DOMINO_CLAUDE_MODEL"); v != "" {
		cfg.ClaudeModel = v
	}
	if v := os.Getenv("DOMINO_CODEX_MODEL"); v != "" {
		cfg.CodexModel = v
	}
	if v := os.Getenv("DOMINO_AUTH_PORT"); v != "" {
		if p, err := strconv.Atoi(v); err == nil && p > 0 {
			cfg.Addr = ":" + strconv.Itoa(p)
			if os.Getenv("DOMINO_AUTH_PUBLIC_URL") == "" {
				cfg.PublicBaseURL = loopbackURL(p)
			}
		}
	}
	return cfg
}
