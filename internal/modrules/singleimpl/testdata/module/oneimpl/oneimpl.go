// Package oneimpl implements one.Port without importing it.
package oneimpl

// Adapter implements one.Port.
type Adapter struct{}

// DoOne implements one.Port.
func (Adapter) DoOne() {}
