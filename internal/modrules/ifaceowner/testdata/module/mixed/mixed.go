// Package mixed has an interface with an implementation beside it and one in another package.
package mixed

// Store is implemented here and in mixedimpl.
type Store interface{ GetMixed() }

type a struct{}

func (a) GetMixed() {}

// New returns the local implementation as the interface.
func New() Store { return a{} }
