// Package nested returns its interface in a slice, in a named result and from a method.
package nested

// Item is declared beside two implementations and only appears in results.
type Item interface{ DoNested() }

type itemA struct{}

func (itemA) DoNested() {}

type itemB struct{}

func (itemB) DoNested() {}

// All returns the items in a slice.
func All() []Item { return []Item{itemA{}, itemB{}} }

type registry struct{}

// Lookup returns an item in a named result.
func (registry) Lookup() (it Item, err error) { return itemA{}, nil }

// Registry returns the registry.
func Registry() registry { return registry{} }
