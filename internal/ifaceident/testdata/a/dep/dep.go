// Package dep declares the interfaces package a imports directly.
package dep

import "a/far"

// Exported has the method a's T and U match by name.
type Exported interface {
	Match(n int) error
}

// unexported is not visible outside dep.
type unexported interface{ Hidden() }

// inner is unexported, but Outer embeds it.
type inner interface{ Inner(s string) }

// Outer embeds an unexported interface and one from a package a does not
// import.
type Outer interface {
	inner
	far.Deep
}

// Concrete is an exported type that is not an interface.
type Concrete struct{}

// Plain is a method of a concrete type; far declares no Plain.
func (Concrete) Plain() {} // want `^not foreign, not local$`
