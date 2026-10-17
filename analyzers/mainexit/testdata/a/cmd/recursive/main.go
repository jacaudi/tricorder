// Command recursive calls main from main; its exit is still reported once.
package main

import (
	"os"

	"github.com/spf13/cobra"
)

func main() {
	if len(os.Args) > 5 {
		os.Args = os.Args[1:]
		main()
		return
	}
	if err := newRootCmd().Execute(); err != nil {
		os.Exit(1) // want `^every Execute error exits with the same code`
	}
}

func newRootCmd() *cobra.Command {
	return &cobra.Command{Use: "recursive"}
}
