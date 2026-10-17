// Package cobra is a minimal stub of github.com/spf13/cobra for tests.
package cobra

import "context"

// Command mirrors the cobra.Command members the fixtures use.
type Command struct {
	Use string
}

func (c *Command) Execute() error { return nil }

func (c *Command) ExecuteC() (*Command, error) { return c, nil }

func (c *Command) ExecuteContext(ctx context.Context) error { return nil }

// CheckErr prints msg and exits with code 1 when msg is not nil.
func CheckErr(msg any) {}
