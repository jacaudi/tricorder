// Package generic has one implementation and one generic type that would
// also satisfy the interface.
package generic

// Port has one non-generic implementation.
type Port interface{ DoGeneric() }

// Adapter implements Port.
type Adapter struct{}

// DoGeneric implements Port.
func (Adapter) DoGeneric() {}

// Box has the method set of Port once instantiated, and is not counted.
type Box[T any] struct{ v T }

// DoGeneric has Port's signature.
func (Box[T]) DoGeneric() {}
