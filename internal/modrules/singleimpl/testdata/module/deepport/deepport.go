// Package deepport has an importable interface whose one implementation is in
// an internal package it cannot import.
package deepport

// Port has one implementation, in deep/internal/adapter, which only packages
// under deep may import.
type Port interface{ DoDeep() }
