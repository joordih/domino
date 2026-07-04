package ai

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type CodexCLI struct {
	Command string
	Model   string
	Runner  CommandRunner
}

func (c *CodexCLI) runner() CommandRunner {
	if c.Runner != nil {
		return c.Runner
	}
	return defaultRunner{}
}

func (c *CodexCLI) bin() string {
	if strings.TrimSpace(c.Command) == "" {
		return "codex"
	}
	return c.Command
}

func (c *CodexCLI) Name() string {
	return "codex-cli"
}

func (c *CodexCLI) AuthStatus(ctx context.Context) (string, bool) {
	out, err := c.runner().CombinedOutput(ctx, c.bin(), "login", "status")
	text := strings.TrimSpace(string(out))
	if err != nil {
		return text, false
	}
	ok := strings.Contains(strings.ToLower(text), "logged in")
	return text, ok
}

func (c *CodexCLI) Generate(ctx context.Context, in Input) (string, error) {
	if err := checkBinary(c.runner(), ctx, c.bin()); err != nil {
		return "", fmt.Errorf("codex cli not found: %w", err)
	}
	status, ok := c.AuthStatus(ctx)
	if !ok {
		return "", fmt.Errorf("codex not authenticated (subscription login required): %s", status)
	}
	prompt := BuildPrompt(in)
	tmp, err := os.CreateTemp("", "domino-codex-*.md")
	if err != nil {
		return "", err
	}
	tmpPath := tmp.Name()
	_ = tmp.Close()
	defer os.Remove(tmpPath)
	args := []string{"exec", "--sandbox", "read-only", "-o", tmpPath}
	if strings.TrimSpace(c.Model) != "" {
		args = append(args, "-m", c.Model)
	}
	args = append(args, prompt)
	out, err := c.runner().CombinedOutput(ctx, c.bin(), args...)
	if err != nil {
		return "", fmt.Errorf("codex exec: %w: %s", err, strings.TrimSpace(string(out)))
	}
	data, err := os.ReadFile(tmpPath)
	if err != nil {
		return "", err
	}
	text := strings.TrimSpace(string(data))
	if text == "" {
		text = strings.TrimSpace(string(out))
	}
	if text == "" {
		return "", fmt.Errorf("codex returned empty report")
	}
	return text, nil
}

func WriteReport(root, filename, body string) (string, error) {
	if strings.TrimSpace(filename) == "" {
		filename = "domino-impact.md"
	}
	path := filename
	if !filepath.IsAbs(path) {
		path = filepath.Join(root, filename)
	}
	header := "# Domino Impact Report\n\n"
	if !strings.HasPrefix(body, "#") {
		body = header + body
	}
	if err := os.WriteFile(path, []byte(body+"\n"), 0o644); err != nil {
		return "", err
	}
	return path, nil
}
