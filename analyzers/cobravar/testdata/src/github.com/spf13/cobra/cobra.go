// Package cobra is a minimal stub of github.com/spf13/cobra for tests.
package cobra

// Command mirrors the cobra.Command fields the fixtures set.
type Command struct {
	Use  string
	RunE func(cmd *Command, args []string) error
}
