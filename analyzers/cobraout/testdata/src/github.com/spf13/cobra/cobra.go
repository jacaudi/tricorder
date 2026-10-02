// Package cobra is a minimal stub of github.com/spf13/cobra for tests.
package cobra

import (
	"context"
	"io"
)

// Command mirrors the cobra.Command members the fixtures use.
type Command struct {
	Use           string
	Run           func(cmd *Command, args []string)
	RunE          func(cmd *Command, args []string) error
	PreRun        func(cmd *Command, args []string)
	SilenceUsage  bool
	SilenceErrors bool
}

func (c *Command) OutOrStdout() io.Writer { return io.Discard }

func (c *Command) ErrOrStderr() io.Writer { return io.Discard }

func (c *Command) Println(i ...any) {}

func (c *Command) AddCommand(cmds ...*Command) {}

func (c *Command) Execute() error { return nil }

func (c *Command) ExecuteC() (*Command, error) { return c, nil }

func (c *Command) ExecuteContext(ctx context.Context) error { return nil }

func (c *Command) ExecuteContextC(ctx context.Context) (*Command, error) { return c, nil }
