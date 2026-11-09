// Package linedir has an interface whose position a //line directive moves.
package linedir

//line moved.go:100:1
type Port interface{ DoLinedir() }

// Adapter implements Port.
type Adapter struct{}

// DoLinedir implements Port.
func (Adapter) DoLinedir() {}
