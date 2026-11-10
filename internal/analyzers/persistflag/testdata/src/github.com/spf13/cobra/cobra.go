// Package cobra is a minimal stub of github.com/spf13/cobra for tests.
package cobra

import "github.com/spf13/pflag"

// Command mirrors the cobra.Command members the fixtures use.
type Command struct {
	Use string
}

func (c *Command) Flags() *pflag.FlagSet { return &pflag.FlagSet{} }

func (c *Command) PersistentFlags() *pflag.FlagSet { return &pflag.FlagSet{} }
