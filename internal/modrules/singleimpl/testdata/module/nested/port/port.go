// Package port has an importable interface whose one implementation is in an
// internal package of its parent, which it can import.
package port

// Port has one implementation, in nested/internal/impl.
type Port interface{ DoNested() }
