package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newIndexCmd() *cobra.Command {
	var incremental bool
	var scipPath string
	cmd := &cobra.Command{
		Use:   "index",
		Short: "Build dependency graph",
		Run: func(cmd *cobra.Command, args []string) {
			idx, g, err := loadGraph(incremental, scipPath)
			if err != nil {
				exitErr(err)
			}
			defer idx.Close()
			printIndexed(len(g.Nodes))
			fmt.Printf("nodes=%d edges=%d\n", len(g.Nodes), len(g.Edges))
		},
	}
	cmd.Flags().BoolVar(&incremental, "incremental", false, "use hash cache for incremental indexing")
	cmd.Flags().StringVar(&scipPath, "scip", "", "merge SCIP index file")
	return cmd
}
