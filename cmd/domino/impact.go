package main

import (
	"context"
	"fmt"
	"os"

	"github.com/jordih/domino/internal/epicenter"
	"github.com/jordih/domino/internal/report"
	"github.com/jordih/domino/internal/report/ai"
	"github.com/spf13/cobra"
)

func newImpactCmd() *cobra.Command {
	var format string
	var since string
	var rollupBy string
	var withReport bool
	var reportProvider string
	var ciMode bool
	var minScore float64
	var configPath string
	cmd := &cobra.Command{
		Use:   "impact [files...]",
		Short: "Show affected files with depth and score",
		Run: func(cmd *cobra.Command, args []string) {
			idx, g, err := loadGraph(false, "")
			if err != nil {
				exitErr(err)
			}
			defer idx.Close()
			origins, err := resolveOrigins(args, since)
			if err != nil {
				exitErr(err)
			}
			if len(origins) == 0 {
				exitErr(fmt.Errorf("no changed files; pass paths or run inside a git repo"))
			}
			result := computeImpact(g, origins, since, minScore)
			switch format {
			case "json":
				data, err := report.JSONImpact(result)
				if err != nil {
					exitErr(err)
				}
				fmt.Println(string(data))
			case "mermaid":
				fmt.Print(report.MermaidImpact(result, origins))
			default:
				fmt.Print(report.HumanImpact(result))
				if rollupBy != "" {
					rollups := loadRollups(result, configPath, rollupBy)
					for _, r := range rollups {
						fmt.Printf("  rollup %s score=%.2f files=%d\n", r.Name, r.Score, len(r.Files))
					}
				}
			}
			if ciMode {
				critical := criticalPaths(g, result)
				if len(critical) > 0 {
					os.Exit(2)
				}
			}
			if withReport {
				ecfg := epicenterConfig()
				provCfg := epicenter.ApplyReportProvider(ecfg.AIReportConfig(), reportProvider)
				path, err := ai.GenerateReport(context.Background(), ai.GenerateOptions{
					Root:       rootDir,
					ConfigPath: configPath,
					Graph:      g,
					Result:     result,
					Provider:   provCfg,
					Hints:      idx.Engine().DynamicHints(),
				})
				if err != nil {
					exitErr(err)
				}
				fmt.Fprintf(os.Stderr, "report written to %s\n", path)
			}
		},
	}
	cmd.Flags().StringVar(&format, "format", "human", "output format: human, json, mermaid")
	cmd.Flags().StringVar(&since, "since", "HEAD", "git ref for changed files")
	cmd.Flags().StringVar(&rollupBy, "by", "", "rollup by feature or module")
	cmd.Flags().BoolVar(&withReport, "report", false, "generate AI impact report")
	cmd.Flags().StringVar(&reportProvider, "provider", "", "AI provider: claude, codex, backend, claude-cli, codex-cli")
	cmd.Flags().BoolVar(&ciMode, "ci", false, "exit 2 when critical high fan-in files are affected")
	cmd.Flags().Float64Var(&minScore, "min-score", 0, "minimum impact score")
	cmd.Flags().StringVar(&configPath, "config", "domino.yaml", "path to domino.yaml")
	return cmd
}
