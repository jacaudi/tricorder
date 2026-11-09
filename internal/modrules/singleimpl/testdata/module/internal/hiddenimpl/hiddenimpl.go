// Package hiddenimpl implements hidden.Port without importing it.
package hiddenimpl

// Adapter implements hidden.Port.
type Adapter struct{}

// DoHidden implements hidden.Port.
func (Adapter) DoHidden() {}
