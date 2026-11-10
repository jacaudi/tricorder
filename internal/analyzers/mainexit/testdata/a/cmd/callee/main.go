// Command callee executes in main and exits in fail, a function main calls
// directly, with the same code for every error.
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func main() {
	if err := newRootCmd().Execute(); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "callee:", err)
	flush()
	os.Exit(1) // want `^every Execute error exits with the same code`
}

// flush is not called by main directly, so its exit is not checked.
func flush() {
	if os.Getenv("FLUSH") != "" {
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	return &cobra.Command{Use: "callee"}
}
