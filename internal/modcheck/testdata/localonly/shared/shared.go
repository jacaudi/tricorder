// Package shared has an interface another package references.
package shared

// Walker is referenced here and by shareduser.
type Walker interface{ WalkShared() }

func visit(w Walker) { w.WalkShared() }
