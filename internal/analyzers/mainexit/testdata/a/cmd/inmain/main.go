// Command inmain decodes the Execute error with errors.Is in main and exits
// once, so it is compliant.
package main

import (
	"errors"
	"os"

	"github.com/spf13/cobra"
)

var errUsage = errors.New("usage")

func main() {
	code := 0
	if err := newRootCmd().Execute(); err != nil {
		code = 1
		if errors.Is(err, errUsage) {
			code = 2
		}
	}
	os.Exit(code)
}

func newRootCmd() *cobra.Command {
	return &cobra.Command{Use: "inmain"}
}
