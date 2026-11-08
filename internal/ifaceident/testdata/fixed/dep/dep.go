// Package dep declares the interface package f imports.
package dep

// Exported has the method f's types match by name.
type Exported interface {
	Match(n int) error // want `^not fixed$`
}
