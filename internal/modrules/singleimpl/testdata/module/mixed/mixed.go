// Package mixed has an importable interface whose one implementation is in an
// internal package.
package mixed

// Port has one implementation, in mixed/internal/impl.
type Port interface{ DoMixed() }
