// Package cobra is a minimal stub of github.com/spf13/cobra for tests.
package cobra

// Command mirrors the cobra.Command fields the analyzer inspects.
type Command struct {
	Use     string
	Short   string
	Long    string
	Example string
	Hidden  bool
	Run     func(cmd *Command, args []string)
	RunE    func(cmd *Command, args []string) error
}
