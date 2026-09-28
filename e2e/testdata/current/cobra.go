package fixture

import "github.com/spf13/cobra"

func newRootCmd() *cobra.Command {
	return &cobra.Command{
		Use: "root",
		Run: func(cmd *cobra.Command, args []string) {},
	}
}
