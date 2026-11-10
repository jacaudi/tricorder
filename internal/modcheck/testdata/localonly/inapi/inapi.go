// Package inapi returns its interface from an exported function.
package inapi

// Walker is in the exported API.
type Walker interface{ WalkInapi() }

// New returns the interface.
func New() Walker { return nil }
