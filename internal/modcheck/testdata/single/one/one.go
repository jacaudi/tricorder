// Package one has an interface with one production implementation elsewhere.
package one

// Port has one implementation, in package oneimpl.
type Port interface{ DoOne() }
