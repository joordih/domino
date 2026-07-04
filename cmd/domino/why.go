package main

import (
	"fmt"

	"github.com/jordih/domino/internal/engine/why"
	"github.com/spf13/cobra"
)

func newWhyCmd() *cobra.Command {
	var withEvidence bool
	cmd := &cobra.Command{
		Use:   "why <from> <to>",
		Short: "Explain impact path between two files",
		Args:  cobra.ExactArgs(2),
		Run: func(cmd *cobra.Command, args []string) {
			idx, g, err := loadGraph(false, "")
			if err != nil {
				exitErr(err)
			}
			defer idx.Close()
			path, ok := why.Explain(g, args[0], args[1])
			if !ok {
				exitErr(fmt.Errorf("no path from %s to %s", args[0], args[1]))
			}
			if withEvidence {
				fmt.Print(why.FormatEvidence(path, args[0], args[1]))
			} else {
				fmt.Printf("path found: %d hops\n", len(path.Steps))
			}
		},
	}
	cmd.Flags().BoolVar(&withEvidence, "evidence", false, "print evidence chain")
	return cmd
}
