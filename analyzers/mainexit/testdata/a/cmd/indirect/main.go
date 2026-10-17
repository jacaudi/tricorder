// Command indirect executes a cobra command another package builds, but does
// not import cobra itself, so the decode-once clause does not apply.
package main

import (
	"os"

	"a/internal/cli"
)

func main() {
	if err := cli.Root().Execute(); err != nil {
		os.Exit(1)
	}
}
