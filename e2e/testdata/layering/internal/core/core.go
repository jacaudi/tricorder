// Package core is the bottom layer: its import of cli points upward.
package core

import "example.com/layering/internal/cli"

// Name returns the command name.
func Name() string { return cli.Name }
