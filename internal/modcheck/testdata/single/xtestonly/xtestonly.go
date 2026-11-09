// Package xtestonly has an interface whose only implementation is in its
// external test package.
package xtestonly

// Port has one implementation, in the external test package.
type Port interface{ DoXtest() }
