// Package own has an exported interface that only the package uses.
package own

// Walker is used by visit alone.
type Walker interface{ Walk(node string) }

func visit(w Walker) { w.Walk("") }
