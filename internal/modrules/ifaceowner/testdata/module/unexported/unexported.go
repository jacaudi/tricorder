// Package unexported has an unexported interface beside two implementations.
package unexported

type store interface{ GetUnexported() }

type a struct{}

func (a) GetUnexported() {}

type b struct{}

func (b) GetUnexported() {}

// New returns an implementation as the unexported interface.
func New() store { return a{} }
