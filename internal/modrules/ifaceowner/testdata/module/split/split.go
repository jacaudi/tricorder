// Package split has an interface whose implementations are all in another package.
package split

// Store is implemented by splitimpl only.
type Store interface{ GetSplit() }

// New returns nothing the interface needs.
func New() Store { return nil }
