// Package cobra is a minimal stub of github.com/spf13/cobra for tests.
package cobra

// Command mirrors the cobra.Command fields the helpers inspect.
type Command struct {
	Use                string
	Run                func(cmd *Command, args []string)
	RunE               func(cmd *Command, args []string) error
	PreRunE            func(cmd *Command, args []string) error
	PersistentPreRunE  func(cmd *Command, args []string) error
	PersistentPostRunE func(cmd *Command, args []string) error
	ValidArgsFunction  func(cmd *Command, args []string) []string
}
