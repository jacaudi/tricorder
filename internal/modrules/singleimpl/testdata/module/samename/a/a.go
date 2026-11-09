// Package x has an interface whose one implementation is in another package
// named x.
package x

// Port has one implementation, in a package with the same name.
type Port interface{ DoSamename() }
