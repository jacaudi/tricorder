// Package testfake has a production implementation and a fake.
package testfake

// Port has one production implementation and one fake.
type Port interface{ DoTestfake() }

// Adapter implements Port.
type Adapter struct{}

// DoTestfake implements Port.
func (Adapter) DoTestfake() {}
