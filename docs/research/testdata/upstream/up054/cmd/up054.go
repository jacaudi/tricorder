// Package cmd shows a cobra command that ignores cmd.Context.
package cmd

import (
	"context"

	"github.com/spf13/cobra"
)

// NewRootCmd builds the root command.
func NewRootCmd() *cobra.Command {
	return &cobra.Command{
		Use: "up054",
		RunE: func(_ *cobra.Command, _ []string) error {
			return run(context.Background()) // UP-54: cobra handler uses Background, not cmd.Context
		},
	}
}

func run(ctx context.Context) error {
	return ctx.Err()
}
