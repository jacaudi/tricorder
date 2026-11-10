package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// usageError is a mistake in the command line: exit status 2.
type usageError struct{ err error }

func (e usageError) Error() string { return e.err.Error() }
func (e usageError) Unwrap() error { return e.err }

func main() {
	if err := newRootCmd().ExecuteContext(context.Background()); err != nil {
		os.Exit(exitCode(err))
	}
}

// exitCode maps the error a run returned to the exit status (go-standards §6.3):
// 0 for none, 2 for a usage error, 1 for every other failure. Cobra has printed it.
func exitCode(err error) int {
	if err == nil {
		return 0
	}
	if _, ok := errors.AsType[usageError](err); ok { //nolint:errcheck // false positive: AsType's second result is a bool
		return 2
	}
	return 1
}

// noArgs is the Args of every command: none take arguments.
func noArgs(cmd *cobra.Command, args []string) error {
	if len(args) > 0 {
		return usageError{fmt.Errorf("unexpected argument %q; %s takes no arguments", args[0], cmd.CommandPath())}
	}
	return nil
}
