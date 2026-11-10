// Package genonly has an interface whose only implementations are generated.
package genonly

// Store is implemented by two generated mocks.
type Store interface{ GetGenonly() }

// New returns no implementation.
func New() Store { return nil }
