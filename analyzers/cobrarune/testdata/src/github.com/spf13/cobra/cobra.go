// Package cobra is a minimal stub of github.com/spf13/cobra for tests.
package cobra

// Command mirrors the cobra.Command fields the analyzer inspects.
type Command struct {
	Use     string
	Run     func(cmd *Command, args []string)
	RunE    func(cmd *Command, args []string) error
	PreRun  func(cmd *Command, args []string)
	PreRunE func(cmd *Command, args []string) error
}
