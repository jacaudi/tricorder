// Package doublepkg has an interface whose only implementation lives in a
// package named like a test-double package.
package doublepkg

// Port has one implementation, in porttest.
type Port interface{ DoDouble() }
