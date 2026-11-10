package writes

import (
	"fmt"

	"github.com/spf13/cobra"
)

func testCmd() *cobra.Command {
	return &cobra.Command{
		Use: "test",
		Run: func(cmd *cobra.Command, args []string) { fmt.Println("in a test") },
	}
}
