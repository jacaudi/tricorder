// Package testuse has an interface that only its own test takes as a parameter.
package testuse

// Store is declared beside two implementations; only testuse_test.go takes it.
type Store interface{ GetTestuse() }

type a struct{}

func (a) GetTestuse() {}

type b struct{}

func (b) GetTestuse() {}

// New returns an implementation as the interface.
func New() Store { return a{} }
