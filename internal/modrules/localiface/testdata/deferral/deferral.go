// Package deferral has an interface with exactly one production implementation.
package deferral

// Walker is used inside the package only and implemented once.
type Walker interface{ Walk(node string) }

type walker struct{}

func (walker) Walk(string) {}

func visit(w Walker) { w.Walk("") }

// Visit visits with the one implementation.
func Visit() { visit(walker{}) }
