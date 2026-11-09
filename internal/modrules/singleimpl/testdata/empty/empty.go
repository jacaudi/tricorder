// Package empty has an empty interface and one type, which satisfies it.
package empty

// Any has no methods, so it is not an interface to report.
type Any interface{}

// Only is the module's one type: the one implementation of Any.
type Only struct{}
