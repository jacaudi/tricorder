// Package unexported has an unexported interface with one implementation.
package unexported

type port interface{ DoUnexported() }

// Adapter implements port.
type Adapter struct{}

// DoUnexported implements port.
func (Adapter) DoUnexported() {}

var _ port = Adapter{}
