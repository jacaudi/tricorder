// Package one has an interface whose one implementation is in another package.
package one

// Port has one implementation, in oneimpl.
type Port interface{ DoOne() }
