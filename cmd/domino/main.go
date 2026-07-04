package main

import (
	"fmt"
	"os"

	"github.com/jordih/domino/internal/tui"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var rootDir string

func main() {
	if len(os.Args) == 1 && interactiveTerminal() {
		if err := tui.Run(tuiBackend{}); err != nil {
			os.Exit(1)
		}
		return
	}
	root := newRootCmd()
	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

func interactiveTerminal() bool {
	return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
}

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "domino",
		Short: "Local-first dependency impact analysis",
	}
	cmd.PersistentFlags().StringVar(&rootDir, "root", ".", "project root")
	cmd.AddCommand(
		newIndexCmd(),
		newImpactCmd(),
		newTestsCmd(),
		newDoctorCmd(),
		newWhyCmd(),
		newAuthCmd(),
		newReportCmd(),
		newPacksCmd(),
		newCoverageCmd(),
		newTUICmd(),
	)
	return cmd
}

func exitErr(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
