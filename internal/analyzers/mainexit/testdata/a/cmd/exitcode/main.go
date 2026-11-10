// Command exitcode decodes the Execute error in exitCode, a same-package
// function called in the os.Exit argument, so it is compliant.
package main

import (
	"errors"
	"os"

	"github.com/spf13/cobra"
)

type usageError struct{ error }

func main() {
	err := newRootCmd().Execute()
	os.Exit(exitCode(err))
}

func exitCode(err error) int {
	var usage usageError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &usage):
		return 2
	default:
		return 1
	}
}

func newRootCmd() *cobra.Command {
	return &cobra.Command{Use: "exitcode"}
}
