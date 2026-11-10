// Package unused has an interface beside two implementations that nothing references.
package unused

// Walker is declared beside two implementations and never named.
type Walker interface{ WalkUnused() }

type a struct{}

func (a) WalkUnused() {}

type b struct{}

func (b) WalkUnused() {}
