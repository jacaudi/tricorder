// Package ownpkg has an interface and its one implementation together.
package ownpkg

// Port has one implementation, in its own package.
type Port interface{ DoOwn() }

// Adapter implements Port.
type Adapter struct{}

// DoOwn implements Port.
func (Adapter) DoOwn() {}
