// Command inner executes and exits in execute, a function main calls
// directly.
package main

import (
	"os"

	"github.com/spf13/cobra"
)

func main() {
	execute()
}

func execute() {
	if _, err := newRootCmd().ExecuteC(); err != nil {
		os.Exit(1) // want `^every Execute error exits with the same code`
	}
}

func newRootCmd() *cobra.Command {
	return &cobra.Command{Use: "inner"}
}
