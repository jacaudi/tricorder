// Package x implements the other package x's Port without importing it.
package x

// Adapter implements the other package's Port.
type Adapter struct{}

// DoSamename implements the other package's Port.
func (Adapter) DoSamename() {}
