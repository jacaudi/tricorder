package a

import (
	"context"

	"github.com/spf13/cobra"
)

func testCmd() *cobra.Command {
	return &cobra.Command{
		Use:  "test",
		RunE: func(cmd *cobra.Command, args []string) error { return work(context.Background()) },
	}
}
