// Package testonly has an exported interface that only its own test uses.
package testonly

// Walker is used by the in-package test alone.
type Walker interface{ Walk(node string) }
