// Command astype exits in fail, a function main calls directly, which
// decodes the error with errors.AsType, so it is compliant.
package main

import (
	"errors"
	"os"

	"github.com/spf13/cobra"
)

type usageError struct{ error }

func main() {
	if err := newRootCmd().Execute(); err != nil {
		fail(err)
	}
}

func fail(err error) {
	if _, ok := errors.AsType[usageError](err); ok {
		os.Exit(2)
	}
	os.Exit(1)
}

func newRootCmd() *cobra.Command {
	return &cobra.Command{Use: "astype"}
}
