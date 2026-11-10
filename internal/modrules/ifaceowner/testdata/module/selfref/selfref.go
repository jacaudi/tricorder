// Package selfref has an interface whose implementations take it as a parameter.
package selfref

// Node names itself as a parameter and a result of its own method, so its
// implementations take it as a parameter.
type Node interface{ Join(n Node) Node }

type a struct{}

func (a) Join(n Node) Node { return n }

type b struct{}

func (b) Join(n Node) Node { return n }

// New returns a node.
func New() Node { return a{} }
