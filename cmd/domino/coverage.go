package main

import (
	"fmt"

	"github.com/jordih/domino/internal/coverage"
	"github.com/spf13/cobra"
)

func newCoverageCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "coverage",
		Short: "Coverage utilities",
	}
	var format string
	var testID string
	var file string
	ingest := &cobra.Command{
		Use:   "ingest",
		Short: "Ingest coverage file",
		Run: func(cmd *cobra.Command, args []string) {
			rep, err := coverage.Ingest(format, testID, file)
			if err != nil {
				exitErr(err)
			}
			fmt.Printf("ingested %d edges format=%s\n", len(rep.Edges), rep.Format)
		},
	}
	ingest.Flags().StringVar(&format, "format", "", "coverage format: go, lcov, istanbul, cobertura")
	ingest.Flags().StringVar(&testID, "test-id", "", "test identifier")
	ingest.Flags().StringVar(&file, "file", "", "coverage file path")
	cmd.AddCommand(ingest)
	return cmd
}
