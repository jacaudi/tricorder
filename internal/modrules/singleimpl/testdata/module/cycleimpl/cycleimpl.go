// Package cycleimpl imports cycle.
package cycleimpl

import "fixture/singleimpl/cycle"

// Adapter implements cycle.Port.
type Adapter struct{ Item cycle.Item }

// DoCycle implements cycle.Port.
func (Adapter) DoCycle() {}
