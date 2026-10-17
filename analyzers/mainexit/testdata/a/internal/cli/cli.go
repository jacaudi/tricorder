// Package cli builds and runs a command for another package's main.
package cli

import (
	"errors"

	"github.com/spf13/cobra"
)

var errUsage = errors.New("usage")

// Root returns the root command.
func Root() *cobra.Command { return &cobra.Command{Use: "cli"} }

// Execute runs the root command and returns the exit code.
func Execute() int { return Code(Root().Execute()) }

// Code maps err to an exit code.
func Code(err error) int {
	switch {
	case err == nil:
		return 0
	case errors.Is(err, errUsage):
		return 2
	default:
		return 1
	}
}
