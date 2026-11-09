// Package local has an implementation declared inside a function.
package local

// Port has one implementation, declared in a function body.
type Port interface{ DoLocal() }

// New returns a Port built from a function-local type.
func New(p Port) Port {
	type wrapper struct{ Port }
	return wrapper{p}
}
