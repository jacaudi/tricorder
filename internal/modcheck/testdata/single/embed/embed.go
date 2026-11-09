// Package embed has a struct that embeds the interface.
package embed

// Port has one embedding implementation.
type Port interface{ DoEmbed() }

// Wrapper embeds Port, so it has Port's method set.
type Wrapper struct{ Port }
