// Package cycle has an interface that breaks an import cycle.
package cycle

// Item is named by the implementation's package.
type Item struct{}

// Port has one implementation, in a package that imports this one.
type Port interface{ DoCycle() }
