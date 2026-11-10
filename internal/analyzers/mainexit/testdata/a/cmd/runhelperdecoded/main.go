// Command runhelperdecoded executes in run, a function main calls directly,
// and decodes the error with errors.As in main, so it is compliant.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

type usageError struct{ error }

func main() {
	code := 0
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "runhelperdecoded:", err)
		code = 1
		var usage usageError
		if errors.As(err, &usage) {
			code = 2
		}
	}
	os.Exit(code)
}

func run() error { return newRootCmd().Execute() }

func newRootCmd() *cobra.Command {
	return &cobra.Command{Use: "runhelperdecoded"}
}
