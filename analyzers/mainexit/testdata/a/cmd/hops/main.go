// Command hops exits with a code another package computes, fleet-cli's
// os.Exit(cli.Execute()) shape: the decoding cannot be seen, so it is
// skipped.
package main

import (
	"os"

	"a/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
