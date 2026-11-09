// Package cycleimpl imports cycle directly.
package cycleimpl

import "fixture/single/cycle"

// Adapter implements cycle.Port.
type Adapter struct{ Item cycle.Item }

// DoCycle implements cycle.Port.
func (Adapter) DoCycle() {}
