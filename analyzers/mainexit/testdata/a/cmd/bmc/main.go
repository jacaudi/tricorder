// Command bmc exits 3 for one error class, a documented code above 2
// (D159): decode-once does not report it, but it is still a second exit.
package main

import (
	"os"

	"github.com/spf13/cobra"
)

func main() {
	err := newRootCmd().Execute()
	if err != nil && os.Getenv("BMC") != "" {
		os.Exit(3)
	}
	if err != nil {
		os.Exit(1) // want `^main exits in 2 places` `^every Execute error exits with the same code`
	}
}

func newRootCmd() *cobra.Command {
	return &cobra.Command{Use: "bmc"}
}
