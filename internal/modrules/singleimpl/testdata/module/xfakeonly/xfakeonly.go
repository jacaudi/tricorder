// Package xfakeonly has an interface whose only implementation is in its
// external test package.
package xfakeonly

// Port has one implementation, in the external test package.
type Port interface{ DoXfakeonly() }
