// Command notcobra imports cobra, but the Execute it calls is its own type's
// method, not a cobra.Command's.
package main

import (
	"os"

	"github.com/spf13/cobra"
)

type app struct{}

func (app) Execute() error { return nil }

func main() {
	if err := (app{}).Execute(); err != nil {
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	return &cobra.Command{Use: "notcobra"}
}
