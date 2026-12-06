// Package engine sits between core (below it) and cli (above it).
package engine

import (
	"example.com/layering/internal/cli"
	"example.com/layering/internal/core"
)

// Names returns the command name from each layer.
func Names() []string { return []string{core.Name(), cli.Name} }
