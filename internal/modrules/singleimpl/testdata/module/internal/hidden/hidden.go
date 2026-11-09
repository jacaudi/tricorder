// Package hidden has an interface other modules cannot import.
package hidden

// Port has one implementation, in hiddenimpl.
type Port interface{ DoHidden() }
