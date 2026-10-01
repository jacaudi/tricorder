// Package cobra is a minimal stub of github.com/spf13/cobra for tests.
package cobra

import "context"

// ShellCompDirective mirrors cobra.ShellCompDirective.
type ShellCompDirective int

// Command mirrors the cobra.Command members the fixtures use.
type Command struct {
	Use               string
	RunE              func(cmd *Command, args []string) error
	PreRunE           func(cmd *Command, args []string) error
	ValidArgsFunction func(cmd *Command, args []string, toComplete string) ([]string, ShellCompDirective)
}

func (c *Command) Context() context.Context { return context.Background() }

func (c *Command) ExecuteContext(ctx context.Context) error { return nil }
