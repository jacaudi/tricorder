// Package two has an interface with two production implementations.
package two

// Port has two implementations.
type Port interface{ DoTwo() }

// A implements Port.
type A struct{}

// DoTwo implements Port.
func (A) DoTwo() {}

// B implements Port.
type B struct{}

// DoTwo implements Port.
func (*B) DoTwo() {}
