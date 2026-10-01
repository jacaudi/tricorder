// Package helpers builds a command in another package.
package helpers

import "github.com/spf13/cobra"

// New returns a command that does not set SilenceUsage.
func New() *cobra.Command { return &cobra.Command{Use: "helpers"} }
