// Package alias has an interface and an alias of it.
package alias

// Port has one implementation.
type Port interface{ DoAlias() }

// Same is another name for Port: it is not a second declaration to report.
type Same = Port

// Adapter implements Port.
type Adapter struct{}

// DoAlias implements Port.
func (Adapter) DoAlias() {}
