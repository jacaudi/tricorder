// Package zero has an interface nothing implements.
package zero

// Store has no implementation.
type Store interface{ GetZero() }

// New returns no implementation.
func New() Store { return nil }
