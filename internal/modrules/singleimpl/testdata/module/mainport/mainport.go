// Package mainport has an interface whose one implementation is in package
// main.
package mainport

// Port has one implementation, in cmd/mainimpl, which no package can import.
type Port interface{ DoMain() }
