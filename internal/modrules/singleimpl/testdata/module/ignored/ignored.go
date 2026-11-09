// Package ignored has a finding its directive suppresses.
package ignored

// Port has one implementation.
type Port interface{ DoIgnored() } //tricorder:ignore singleimpl // the implementation is the product

// Adapter implements Port.
type Adapter struct{}

// DoIgnored implements Port.
func (Adapter) DoIgnored() {}
