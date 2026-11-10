// Package own references its interface only inside the package, outside its exported API.
package own

// Walker is used by an unexported function only.
type Walker interface{ WalkOwn() }

func visit(w Walker) { w.WalkOwn() }
