// Package a declares Walker and uses it twice.
package a

// Walker is referenced from this package, its tests and package b.
type Walker interface{ Walk() }

// Use takes a Walker.
func Use(w Walker) { w.Walk() }

var _ Walker = nil

// Both embeds Walker: an embedding is a reference too.
type Both interface {
	Walker
}
