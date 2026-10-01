package a

import "github.com/spf13/cobra"

func defineInTest(cmd *cobra.Command) {
	cmd.PersistentFlags().Bool("in-test", false, "usage")
}
