// Command server exits 1 for every Execute error: diyddns-server's shape.
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func main() {
	if err := rootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "server:", err)
		os.Exit(1) // want `^every Execute error exits with the same code; decode it once with errors\.As or errors\.Is so usage errors exit 2 \(go-standards §6\.3\)$`
	}
}

func rootCmd() *cobra.Command {
	return &cobra.Command{Use: "server"}
}
