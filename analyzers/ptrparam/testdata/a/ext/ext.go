// Package ext declares an interface whose method signature fixes package a's
// method.
package ext

// Setter stores a value.
type Setter interface {
	Set(v *string) string
}
