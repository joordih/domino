package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"

	"github.com/jordih/domino/internal/auth"
	"github.com/jordih/domino/internal/engine/doctor"
	"github.com/jordih/domino/internal/epicenter"
	"github.com/jordih/domino/internal/report/ai"
	"github.com/jordih/domino/internal/tui"
	"github.com/spf13/cobra"
)

type tuiBackend struct{}

func newTUICmd() *cobra.Command {
	return &cobra.Command{
		Use:   "tui",
		Short: "Launch the interactive terminal UI",
		Run: func(cmd *cobra.Command, args []string) {
			if err := tui.Run(tuiBackend{}); err != nil {
				exitErr(err)
			}
		},
	}
}

func (tuiBackend) Index(ctx context.Context) (tui.GraphStats, error) {
	idx, g, err := loadGraph(false, "")
	if err != nil {
		return tui.GraphStats{}, err
	}
	defer idx.Close()
	return tui.GraphStats{Nodes: len(g.Nodes), Edges: len(g.Edges)}, nil
}

func (tuiBackend) Impact(ctx context.Context) (tui.ImpactResult, error) {
	idx, g, err := loadGraph(false, "")
	if err != nil {
		return tui.ImpactResult{}, err
	}
	defer idx.Close()
	origins, err := resolveOrigins(nil, "HEAD")
	if err != nil {
		return tui.ImpactResult{}, err
	}
	result := computeImpact(g, origins, "HEAD", 0)
	rows := make([]tui.ImpactRow, len(result.Items))
	for i, item := range result.Items {
		rows[i] = tui.ImpactRow{Path: item.Path, Depth: item.Depth, Score: item.Score}
	}
	return tui.ImpactResult{Origins: result.Origins, Rows: rows, Critical: criticalPaths(g, result)}, nil
}

func (tuiBackend) Tests(ctx context.Context) (tui.TestResult, error) {
	idx, g, err := loadGraph(false, "")
	if err != nil {
		return tui.TestResult{}, err
	}
	defer idx.Close()
	origins, err := resolveOrigins(nil, "HEAD")
	if err != nil {
		return tui.TestResult{}, err
	}
	result := computeImpact(g, origins, "HEAD", 0)
	static := collectTestPaths(g, result)
	return tui.TestResult{Paths: static, Command: suggestTestCommand(static)}, nil
}

func (tuiBackend) Doctor(ctx context.Context) (string, error) {
	idx, g, err := loadGraph(false, "")
	if err != nil {
		return "", err
	}
	defer idx.Close()
	return doctor.Format(doctor.Scan(g, idx.Engine().DynamicHints())), nil
}

func (tuiBackend) GenerateReport(ctx context.Context, provider string) (string, error) {
	idx, g, err := loadGraph(false, "")
	if err != nil {
		return "", err
	}
	defer idx.Close()
	origins, err := resolveOrigins(nil, "HEAD")
	if err != nil {
		return "", err
	}
	if len(origins) == 0 {
		return "", fmt.Errorf("no changed files; edit files or commit a change first")
	}
	result := computeImpact(g, origins, "HEAD", 0)
	ecfg := epicenterConfig()
	provCfg := epicenter.ApplyReportProvider(ecfg.AIReportConfig(), provider)
	return ai.GenerateReport(ctx, ai.GenerateOptions{
		Root:       rootDir,
		ConfigPath: "domino.yaml",
		Graph:      g,
		Result:     result,
		Provider:   provCfg,
		Hints:      idx.Engine().DynamicHints(),
	})
}

func (tuiBackend) AuthStatus() []tui.ProviderStatus {
	return []tui.ProviderStatus{
		{Name: "claude", Linked: auth.Has("claude")},
		{Name: "codex", Linked: auth.Has("codex")},
	}
}

func (tuiBackend) LoginCmd(provider string) *exec.Cmd {
	return exec.Command(os.Args[0], "auth", "login", provider)
}
