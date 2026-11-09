// Package hidden is internal, so no other module can name its interface.
package hidden

// Walker is used by visit alone.
type Walker interface{ Walk(node string) }

func visit(w Walker) { w.Walk("") }
