// Package alias has one implementation and an alias of it.
package alias

// Port has one implementation.
type Port interface{ DoAlias() }

// Adapter implements Port.
type Adapter struct{}

// DoAlias implements Port.
func (Adapter) DoAlias() {}

// Same is another name for Adapter, not a second implementation.
type Same = Adapter
