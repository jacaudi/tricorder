// Package xtest has an interface that its external test package also uses.
package xtest

// Walker is used by visit and by the external test package.
type Walker interface{ Walk(node string) }

func visit(w Walker) { w.Walk("") }
