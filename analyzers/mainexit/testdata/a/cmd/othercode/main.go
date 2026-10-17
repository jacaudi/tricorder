// Command othercode executes in main but takes the exit code from another
// package's function, whose decoding cannot be seen, so it is skipped.
package main

import (
	"os"

	"github.com/spf13/cobra"

	"a/internal/cli"
)

func main() {
	if err := newRootCmd().Execute(); err != nil {
		os.Exit(cli.Code(err))
	}
}

func newRootCmd() *cobra.Command {
	return &cobra.Command{Use: "othercode"}
}
