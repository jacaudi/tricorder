// Command client exits with run's code, which is a constant for every
// Execute error: diyddns-client's shape. This file does not import cobra;
// root.go does.
package main

import (
	"context"
	"os"
)

func main() {
	os.Exit(run()) // want `^every Execute error exits with the same code`
}

func run() int {
	if err := newRootCmd().ExecuteContext(context.Background()); err != nil {
		return 1
	}
	return 0
}
