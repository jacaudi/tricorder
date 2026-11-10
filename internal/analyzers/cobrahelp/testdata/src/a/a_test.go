package a

import "github.com/spf13/cobra"

func testCommand() *cobra.Command {
	return &cobra.Command{Use: "test", Short: "in a test.", RunE: run}
}
