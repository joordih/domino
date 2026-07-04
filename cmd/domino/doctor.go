package main

import (
	"fmt"

	"github.com/jordih/domino/internal/engine/doctor"
	"github.com/spf13/cobra"
)

func newDoctorCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Unresolved dynamic imports and runtime hints",
		Run: func(cmd *cobra.Command, args []string) {
			idx, g, err := loadGraph(false, "")
			if err != nil {
				exitErr(err)
			}
			defer idx.Close()
			issues := doctor.Scan(g, idx.Engine().DynamicHints())
			fmt.Print(doctor.Format(issues))
		},
	}
}
