package cli

import (
	"github.com/spf13/cobra"
)

var workflowCmd = &cobra.Command{
	Use:     "workflow",
	Short:   "Register and inspect workflow definitions",
	Aliases: []string{"wf"},
}

func init() {
	rootCmd.AddCommand(workflowCmd)
}
