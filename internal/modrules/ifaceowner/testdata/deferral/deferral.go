// Package deferral has an interface with one implementation beside it, only returned.
package deferral

// Walker is declared beside its one implementation and only returned.
type Walker interface{ Walk(node string) }

type walker struct{}

func (walker) Walk(string) {}

// New returns the one implementation as the interface.
func New() Walker { return walker{} }
