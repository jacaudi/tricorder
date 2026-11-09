// Package producer has an interface that only another package references.
package producer

// Walker is declared here and used by consumer alone.
type Walker interface{ Walk(node string) }
