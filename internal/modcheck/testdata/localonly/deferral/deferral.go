// Package deferral has an interface with one implementation beside it, used inside the package only.
package deferral

// Walker is implemented once, by walker.
type Walker interface{ WalkDeferral() }

type walker struct{}

func (walker) WalkDeferral() {}

func visit(w Walker) { w.WalkDeferral() }

func init() { visit(walker{}) }
