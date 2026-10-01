package fixture

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newOutCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "out",
		Long:    "Out prints one line.",
		Example: "  tool out",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("done")
			return nil
		},
	}
}

func runOut() error {
	return newOutCmd().Execute()
}
