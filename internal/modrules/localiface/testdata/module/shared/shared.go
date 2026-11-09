// Package shared has an interface that another package uses.
package shared

// Walker is used by visit here and by shareduser.
type Walker interface{ Walk(node string) }

func visit(w Walker) { w.Walk("") }
