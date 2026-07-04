package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/jordih/domino/internal/epicenter"
	"github.com/jordih/domino/internal/gitio"
	"github.com/jordih/domino/internal/graph"
	"github.com/jordih/domino/internal/impact"
	"github.com/jordih/domino/internal/index"
	"github.com/jordih/domino/internal/mapping"
)

func loadGraph(incremental bool, scipPath string) (*index.Indexer, *graph.Graph, error) {
	idx, err := index.New(index.Options{Root: rootDir, SCIPPath: scipPath})
	if err != nil {
		return nil, nil, err
	}
	var g *graph.Graph
	if incremental {
		g, _, err = idx.IndexIncremental()
	} else {
		g, err = idx.IndexFull()
	}
	if err != nil {
		idx.Close()
		return nil, nil, err
	}
	return idx, g, nil
}

func resolveOrigins(args []string, since string) ([]string, error) {
	if len(args) > 0 {
		return args, nil
	}
	return gitio.ChangedFiles(rootDir, since)
}

func computeImpact(g *graph.Graph, origins []string, since string, minScore float64) impact.Result {
	changedSymbols := make(map[string][]string)
	for _, file := range origins {
		syms, err := gitio.DiffSymbols(rootDir, file, since)
		if err == nil && len(syms) > 0 {
			changedSymbols[file] = syms
		}
	}
	return impact.Compute(g, origins, impact.Options{
		Decay:          0.7,
		MinScore:       minScore,
		ChangedSymbols: changedSymbols,
	})
}

func loadRollups(result impact.Result, configPath, by string) []mapping.RollupItem {
	cfg, err := mapping.Load(filepath.Join(rootDir, configPath))
	if err != nil {
		return nil
	}
	inputs := make([]mapping.RollupInput, len(result.Items))
	for i, item := range result.Items {
		inputs[i] = mapping.RollupInput{Path: item.Path, Depth: item.Depth, Score: item.Score}
	}
	return mapping.Rollup(cfg, inputs, by)
}

func epicenterConfig() *epicenter.Config {
	cfg, err := epicenter.Load(rootDir)
	if err != nil {
		return &epicenter.Config{}
	}
	return cfg
}

func criticalPaths(g *graph.Graph, result impact.Result) []string {
	risk := impact.FanInRisk(g)
	var critical []string
	for _, item := range result.Items {
		if risk[item.Path] > 0 {
			critical = append(critical, item.Path)
		}
	}
	return critical
}

func collectTestPaths(g *graph.Graph, result impact.Result) []string {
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

func suggestTestCommand(tests []string) string {
	if len(tests) == 0 {
		return "echo 'no tests to run'"
	}
	return "go test ./..."
}

func printIndexed(count int) {
	fmt.Fprintf(os.Stderr, "indexed %d nodes\n", count)
}
