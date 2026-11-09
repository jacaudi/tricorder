// Package trans has an interface whose implementation imports it only
// transitively.
package trans

// Item is named by transmid.
type Item struct{}

// Port has one implementation, in a package that imports it transitively.
type Port interface{ DoTrans() }
