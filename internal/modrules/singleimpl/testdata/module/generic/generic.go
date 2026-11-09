// Package generic has a generic interface and a type with its method.
package generic

// Port is generic, so it is not reported.
type Port[T any] interface{ DoGeneric() }

// Adapter has Port's method.
type Adapter struct{}

// DoGeneric has Port's method.
func (Adapter) DoGeneric() {}
