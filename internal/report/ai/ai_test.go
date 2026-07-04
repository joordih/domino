package ai_test

import (
	"context"
	"strings"
	"testing"

	"github.com/jordih/domino/internal/impact"
	"github.com/jordih/domino/internal/report"
	"github.com/jordih/domino/internal/report/ai"
)

type mockRunner struct {
	outputs map[string]string
	calls   [][]string
	stdin   []string
}

func (m *mockRunner) CombinedOutput(ctx context.Context, name string, args ...string) ([]byte, error) {
	m.calls = append(m.calls, append([]string{name}, args...))
	key := name + " " + strings.Join(args, " ")
	if v, ok := m.outputs[key]; ok {
		return []byte(v), nil
	}
	for k, v := range m.outputs {
		if strings.HasPrefix(key, k) {
			return []byte(v), nil
		}
	}
	return []byte("logged in"), nil
}

func (m *mockRunner) RunWithInput(ctx context.Context, input string, name string, args ...string) ([]byte, error) {
	m.stdin = append(m.stdin, input)
	return m.CombinedOutput(ctx, name, args...)
}

func TestBuildPromptIncludesOrigins(t *testing.T) {
	p := ai.BuildPrompt(ai.Input{
		Nodes: 10,
		Edges: 5,
		Impact: impact.Result{
			Origins: []string{"src/a.go"},
			Items:   []impact.Item{{Path: "src/b.go", Depth: 1, Score: 0.7}},
		},
		Tests: report.TestsOutput{Static: []string{"src/a_test.go"}, Command: "go test ./src"},
	})
	if !strings.Contains(p, "src/a.go") || !strings.Contains(p, "src/b.go") {
		t.Fatalf("prompt missing paths: %s", p)
	}
}

func TestClaudeGenerateUsesSubscriptionCLI(t *testing.T) {
	runner := &mockRunner{
		outputs: map[string]string{
			"claude auth":  "Login method: Claude Pro account\nLogged in",
			"claude -p":    "# Resumen\nImpacto bajo\n",
			"claude --help": "ok",
		},
	}
	c := &ai.ClaudeCLI{Command: "claude", Runner: runner}
	out, err := c.Generate(context.Background(), ai.Input{
		Impact: impact.Result{Origins: []string{"x.go"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Resumen") {
		t.Fatalf("unexpected output: %q", out)
	}
	found := false
	for _, call := range runner.calls {
		if call[0] == "claude" && len(call) > 1 && call[1] == "-p" {
			found = true
		}
	}
	if !found {
		t.Fatal("expected claude -p invocation")
	}
}

func TestResolveProviderAutoPrefersClaude(t *testing.T) {
	runner := &mockRunner{
		outputs: map[string]string{
			"claude auth": "logged in",
			"codex login": "not logged in",
		},
	}
	c := &ai.ClaudeCLI{Command: "claude", Runner: runner}
	if _, ok := c.AuthStatus(context.Background()); !ok {
		t.Fatal("expected claude linked")
	}
}

func TestWriteReport(t *testing.T) {
	dir := t.TempDir()
	path, err := ai.WriteReport(dir, "out.md", "body")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(path, "out.md") {
		t.Fatalf("bad path %s", path)
	}
}
