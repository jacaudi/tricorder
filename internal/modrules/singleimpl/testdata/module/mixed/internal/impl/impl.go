// Package impl implements mixed.Port without importing it.
package impl

// Adapter implements mixed.Port.
type Adapter struct{}

// DoMixed implements mixed.Port.
func (Adapter) DoMixed() {}
