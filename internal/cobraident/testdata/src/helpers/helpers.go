// Package helpers declares a handler in another package, which Handlers skips.
package helpers

import "github.com/spf13/cobra"

// Run is a handler declared outside the package under analysis.
func Run(cmd *cobra.Command, args []string) error { return nil }
