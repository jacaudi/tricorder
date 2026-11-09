// Package impl implements port.Port without importing it.
package impl

// Adapter implements port.Port.
type Adapter struct{}

// DoNested implements port.Port.
func (Adapter) DoNested() {}
