package main

import (
	"context"
	"fmt"

	"github.com/jordih/domino/internal/epicenter"
	"github.com/jordih/domino/internal/report/ai"
	"github.com/spf13/cobra"
)

func newReportCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "report",
		Short: "AI impact reports",
	}
	cmd.AddCommand(newReportGenerateCmd(), newReportAuthCmd())
	return cmd
}

func newReportGenerateCmd() *cobra.Command {
	var output string
	var provider string
	var since string
	var configPath string
	cmd := &cobra.Command{
		Use:   "generate",
		Short: "Generate AI impact report",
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
				exitErr(fmt.Errorf("no changed files"))
			}
			result := computeImpact(g, origins, since, 0)
			ecfg := epicenterConfig()
			provCfg := epicenter.ApplyReportProvider(ecfg.AIReportConfig(), provider)
			if output != "" {
				provCfg.Output = output
			}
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
			fmt.Println(path)
		},
	}
	cmd.Flags().StringVar(&output, "output", "", "report output filename")
	cmd.Flags().StringVar(&provider, "provider", "", "AI provider: claude, codex, backend, claude-cli, codex-cli")
	cmd.Flags().StringVar(&since, "since", "HEAD", "git ref for changed files")
	cmd.Flags().StringVar(&configPath, "config", "domino.yaml", "path to domino.yaml")
	return cmd
}

func newReportAuthCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "auth",
		Short: "Show linked subscription status",
		Run: func(cmd *cobra.Command, args []string) {
			ecfg := epicenterConfig()
			fmt.Println(ai.AuthSummary(context.Background(), ecfg.AIReportConfig()))
		},
	}
}
