package fixture

import (
	"context"

	"github.com/spf13/cobra"
)

func newCtxCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "ctx",
		Long:    "Ctx checks its context.",
		Example: "  tool ctx",
		RunE: func(cmd *cobra.Command, args []string) error {
			return context.Background().Err()
		},
	}
}
