package ai

import (
	"context"
	"fmt"
	"strings"
)

type ClaudeCLI struct {
	Command string
	Model   string
	Runner  CommandRunner
}

func (c *ClaudeCLI) runner() CommandRunner {
	if c.Runner != nil {
		return c.Runner
	}
	return defaultRunner{}
}

func (c *ClaudeCLI) bin() string {
	if strings.TrimSpace(c.Command) == "" {
		return "claude"
	}
	return c.Command
}

func (c *ClaudeCLI) Name() string {
	return "claude-cli"
}

func (c *ClaudeCLI) AuthStatus(ctx context.Context) (string, bool) {
	out, err := c.runner().CombinedOutput(ctx, c.bin(), "auth", "status", "--text")
	text := strings.TrimSpace(string(out))
	if err != nil {
		return text, false
	}
	ok := strings.Contains(strings.ToLower(text), "logged in") ||
		strings.Contains(strings.ToLower(text), "login method") ||
		strings.Contains(strings.ToLower(text), "organization")
	return text, ok
}

func (c *ClaudeCLI) Generate(ctx context.Context, in Input) (string, error) {
	if err := checkBinary(c.runner(), ctx, c.bin()); err != nil {
		return "", fmt.Errorf("claude cli not found: %w", err)
	}
	status, ok := c.AuthStatus(ctx)
	if !ok {
		return "", fmt.Errorf("claude not authenticated (subscription login required): %s", status)
	}
	prompt := BuildPrompt(in)
	args := []string{
		"-p", "--output-format", "text",
		"--disallowedTools", "Bash,Edit,Write,Read,Glob,Grep,WebFetch,Task,NotebookEdit,TodoWrite",
	}
	if strings.TrimSpace(c.Model) != "" {
		args = append(args, "--model", c.Model)
	}
	out, err := c.runner().RunWithInput(ctx, prompt, c.bin(), args...)
	if err != nil {
		return "", fmt.Errorf("claude -p: %w: %s", err, strings.TrimSpace(string(out)))
	}
	text := strings.TrimSpace(string(out))
	if text == "" {
		return "", fmt.Errorf("claude returned empty report")
	}
	return text, nil
}
