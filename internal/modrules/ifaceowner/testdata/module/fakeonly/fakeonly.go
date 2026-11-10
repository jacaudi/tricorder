// Package fakeonly has an interface whose only implementations are test fakes.
package fakeonly

// Store is implemented in fakeonly_test.go only.
type Store interface{ GetFakeonly() }

// New returns no implementation.
func New() Store { return nil }
