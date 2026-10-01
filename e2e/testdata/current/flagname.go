package fixture

import "github.com/spf13/cobra"

func newFlagCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "flag"}
	cmd.Flags().Bool("dry_run", false, "print the plan without applying it")
	return cmd
}
