// Package ownpkg has an interface and its one implementation together.
package ownpkg

// Port has one implementation, in its own package.
type Port interface{ DoOwn() }

// Adapter implements Port with a pointer receiver.
type Adapter struct{}

// DoOwn implements Port.
func (*Adapter) DoOwn() {}
