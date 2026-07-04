package main

import (
	"fmt"
	"os"

	"github.com/jordih/domino/internal/packs"
	"github.com/spf13/cobra"
)

func newPacksCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "packs",
		Short: "Language pack utilities",
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "validate",
		Short: "Validate language pack definitions",
		Run: func(cmd *cobra.Command, args []string) {
			loader, err := packs.NewLoaderWithRoot(rootDir)
			if err != nil {
				exitErr(err)
			}
			issues := packs.ValidateAll(loader)
			if len(issues) == 0 {
				fmt.Println("all packs valid")
				return
			}
			for name, list := range issues {
				for _, issue := range list {
					fmt.Fprintf(os.Stderr, "%s: %s\n", name, issue)
				}
			}
			os.Exit(1)
		},
	})
	return cmd
}
