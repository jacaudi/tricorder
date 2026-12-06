// Package sub is part of the core layer: its import of engine points upward.
package sub

import "example.com/layering/internal/engine"

// Names returns the engine's names.
func Names() []string { return engine.Names() }
