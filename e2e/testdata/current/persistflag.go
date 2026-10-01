package fixture

import "github.com/spf13/cobra"

func newPersistCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "persist"}
	cmd.PersistentFlags().Bool("dry-run", false, "print the plan without applying it")
	return cmd
}
