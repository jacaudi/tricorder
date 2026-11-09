// Package withfake has a production implementation and a fake.
package withfake

// Port has one production implementation and one fake.
type Port interface{ DoWithfake() }

// Adapter implements Port.
type Adapter struct{}

// DoWithfake implements Port.
func (Adapter) DoWithfake() {}
