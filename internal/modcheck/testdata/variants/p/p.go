// Package p holds an interface whose method mentions a type of p.
package p

// Item is the type the sink's method mentions.
type Item struct{}

// Sink takes items.
type Sink interface {
	Put(Item) error
}

// Real is the production implementation.
type Real struct{}

// Put implements Sink.
func (Real) Put(Item) error { return nil }

// Sink2 has Sink's method set; an interface is never an implementation.
type Sink2 interface {
	Put(Item) error
}
