// Package testport has an interface declared in a test file.
package testport

// Adapter has the method of the interface in port_test.go.
type Adapter struct{}

// DoTestport has the method of the interface in port_test.go.
func (Adapter) DoTestport() {}
