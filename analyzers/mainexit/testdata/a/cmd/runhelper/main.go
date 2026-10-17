// Command runhelper executes in run, a function main calls directly, and exits
// in main with the same code for every error.
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "runhelper:", err)
		os.Exit(1) // want `^every Execute error exits with the same code`
	}
}

func run() error { return newRootCmd().Execute() }

func newRootCmd() *cobra.Command {
	return &cobra.Command{Use: "runhelper"}
}
