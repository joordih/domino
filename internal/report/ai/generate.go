package ai

import (
	"context"
	"path/filepath"

	"github.com/jordih/domino/internal/engine/doctor"
	"github.com/jordih/domino/internal/graph"
	"github.com/jordih/domino/internal/impact"
	"github.com/jordih/domino/internal/mapping"
	"github.com/jordih/domino/internal/report"
)

type GenerateOptions struct {
	Root       string
	ConfigPath string
	Graph      *graph.Graph
	Result     impact.Result
	Provider   ProviderConfig
	Hints      []doctor.RuntimeHint
}

func GenerateReport(ctx context.Context, opts GenerateOptions) (string, error) {
	prov, err := ResolveProvider(opts.Provider)
	if err != nil {
		return "", err
	}
	tests := collectTests(opts.Graph, opts.Result)
	doctorText := doctor.Format(doctor.Scan(opts.Graph, opts.Hints))
	var rollups []mapping.RollupItem
	cfg, err := mapping.Load(filepath.Join(opts.Root, opts.ConfigPath))
	if err == nil {
		inputs := make([]mapping.RollupInput, len(opts.Result.Items))
		for i, item := range opts.Result.Items {
			inputs[i] = mapping.RollupInput{Path: item.Path, Depth: item.Depth, Score: item.Score}
		}
		rollups = mapping.Rollup(cfg, inputs, "feature")
	}
	critical := criticalAffected(opts.Graph, opts.Result)
	body, err := prov.Generate(ctx, Input{
		Root:     opts.Root,
		Impact:   opts.Result,
		Tests:    report.TestsOutput{Static: tests, Command: suggestCommand(tests)},
		Doctor:   doctorText,
		Nodes:    len(opts.Graph.Nodes),
		Edges:    len(opts.Graph.Edges),
		Cycles:   len(opts.Graph.DetectCycles()),
		Rollups:  rollups,
		Critical: critical,
		Provider: prov.Name(),
	})
	if err != nil {
		return "", err
	}
	path, err := WriteReport(opts.Root, opts.Provider.Output, body)
	if err != nil {
		return "", err
	}
	return path, nil
}

func collectTests(g *graph.Graph, result impact.Result) []string {
	seen := make(map[string]bool)
	var tests []string
	allAffected := append([]string{}, result.Origins...)
	for _, item := range result.Items {
		allAffected = append(allAffected, item.Path)
	}
	for _, path := range allAffected {
		id := graph.TestID(path)
		if _, ok := g.Nodes[id]; ok && !seen[path] {
			seen[path] = true
			tests = append(tests, path)
		}
	}
	return tests
}

func criticalAffected(g *graph.Graph, result impact.Result) []string {
	risk := impact.FanInRisk(g)
	var critical []string
	for _, item := range result.Items {
		if risk[item.Path] > 0 {
			critical = append(critical, item.Path)
		}
	}
	return critical
}

func suggestCommand(tests []string) string {
	if len(tests) == 0 {
		return "echo 'no tests to run'"
	}
	return "go test ./..."
}
