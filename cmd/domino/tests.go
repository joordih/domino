package main

import (
	"fmt"

	"github.com/jordih/domino/internal/coverage"
	"github.com/jordih/domino/internal/report"
	"github.com/spf13/cobra"
)

func newTestsCmd() *cobra.Command {
	var format string
	var dynamic bool
	var coverageFile string
	var since string
	cmd := &cobra.Command{
		Use:   "tests [files...]",
		Short: "Suggest tests to run",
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
			result := computeImpact(g, origins, since, 0)
			static := collectTestPaths(g, result)
			out := report.TestsOutput{Static: static, Command: suggestTestCommand(static)}
			if dynamic && coverageFile != "" {
				rep, err := coverage.Load(coverageFile)
				if err != nil {
					exitErr(err)
				}
				ecfg := epicenterConfig()
				if len(ecfg.Coverage.Mappings) > 0 {
					rep.Edges = append(rep.Edges, coverage.ApplyMapping(&coverage.MappingConfig{Mappings: ecfg.Coverage.Mappings})...)
				}
				covers := coverage.ApplyToGraph(rep.Edges)
				var dynamicTests []string
				for test := range covers {
					dynamicTests = append(dynamicTests, test)
				}
				out.Dynamic = coverage.FilterTests(static, dynamicTests)
			}
			switch format {
			case "json":
				data, err := report.JSONTests(out)
				if err != nil {
					exitErr(err)
				}
				fmt.Println(string(data))
			default:
				fmt.Print(report.HumanTests(out))
			}
		},
	}
	cmd.Flags().StringVar(&format, "format", "human", "output format: human, json")
	cmd.Flags().BoolVar(&dynamic, "dynamic", false, "refine tests using coverage data")
	cmd.Flags().StringVar(&coverageFile, "coverage", "", "coverage file path")
	cmd.Flags().StringVar(&since, "since", "HEAD", "git ref for changed files")
	return cmd
}
