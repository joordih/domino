package ai

import (
	"context"
	"fmt"
	"strings"

	"github.com/jordih/domino/internal/auth"
)

func AuthSummary(ctx context.Context, cfg ProviderConfig) string {
	var lines []string
	server := cfg.Server
	if server == "" {
		server = auth.DefaultServer()
	}
	if auth.Has("claude") {
		lines = append(lines, "claude: linked")
	} else {
		lines = append(lines, "claude: not linked")
	}
	if auth.Has("codex") {
		lines = append(lines, "codex: linked")
	} else {
		lines = append(lines, "codex: not linked")
	}
	lines = append(lines, "server: "+server+" (embedded in domino binary)")
	return strings.Join(lines, "\n")
}

func ResolveProvider(cfg ProviderConfig) (Provider, error) {
	name := strings.TrimSpace(cfg.Provider)
	if name == "" || name == "auto" {
		if auth.Has("claude") || auth.Has("codex") {
			name = "backend"
		} else {
			ctx := context.Background()
			claude := &ClaudeCLI{Command: cfg.ClaudeCommand}
			if _, ok := claude.AuthStatus(ctx); ok {
				name = "claude-cli"
			} else {
				codex := &CodexCLI{Command: cfg.CodexCommand}
				if _, ok := codex.AuthStatus(ctx); ok {
					name = "codex-cli"
				} else {
					return nil, fmt.Errorf("no linked subscription; run: domino auth login claude|codex")
				}
			}
		}
	}
	switch name {
	case "backend":
		return &Backend{Server: cfg.Server, Provider: cfg.BackendProvider, Model: cfg.Model}, nil
	default:
		return NewProvider(name, cfg.ClaudeCommand, cfg.CodexCommand, cfg.Model)
	}
}

type ProviderConfig struct {
	Provider        string
	Output          string
	Server          string
	BackendProvider string
	ClaudeCommand   string
	CodexCommand    string
	Model           string
}
