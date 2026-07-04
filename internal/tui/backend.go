package tui

import (
	"context"
	"os/exec"
)

type GraphStats struct {
	Nodes int
	Edges int
}

type ImpactRow struct {
	Path  string
	Depth int
	Score float64
}

type ImpactResult struct {
	Origins  []string
	Rows     []ImpactRow
	Critical []string
}

type TestResult struct {
	Paths   []string
	Command string
}

type ProviderStatus struct {
	Name   string
	Linked bool
}

type Backend interface {
	Index(ctx context.Context) (GraphStats, error)
	Impact(ctx context.Context) (ImpactResult, error)
	Tests(ctx context.Context) (TestResult, error)
	Doctor(ctx context.Context) (string, error)
	GenerateReport(ctx context.Context, provider string) (string, error)
	AuthStatus() []ProviderStatus
	LoginCmd(provider string) *exec.Cmd
}
