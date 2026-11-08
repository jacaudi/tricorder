// Package dep declares the interface package f imports.
package dep

// Exported has the method f's types match by name.
type Exported interface {
	Match(n int) error // want `^not fixed$`
}

// Getter is a generic exported interface.
type Getter[T any] interface {
	GetValue() T // want `^not fixed$`
}

// Base is an exported concrete type whose methods an embedder may override.
type Base struct{}

func (*Base) Fetch(id string) (int, error) { return 0, nil } // want `^not fixed$`

func (Base) Name() string { return "" } // want `^not fixed$`
