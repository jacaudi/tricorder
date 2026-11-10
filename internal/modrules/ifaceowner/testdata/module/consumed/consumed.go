// Package consumed has an interface beside two implementations; another package takes it.
package consumed

// Store is declared beside two implementations and taken by consumeruser.
type Store interface{ GetConsumed() }

type a struct{}

func (a) GetConsumed() {}

type b struct{}

func (b) GetConsumed() {}

// New returns an implementation as the interface.
func New() Store { return a{} }
