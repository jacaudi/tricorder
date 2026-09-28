package fixture

import (
	"context"

	"github.com/spf13/cobra"
)

func handle(c context.Context) error { return c.Err() }

func newRootCmd() *cobra.Command {
	return &cobra.Command{Use: "root", Run: func(cmd *cobra.Command, args []string) {}}
}
