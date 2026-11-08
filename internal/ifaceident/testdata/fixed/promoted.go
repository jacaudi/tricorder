package f

import "f/dep"

// A method that overrides one promoted from an embedded field has the
// promoted method's signature; the embedded type fixes it.
type viaPointer struct{ *dep.Base }

func (viaPointer) Fetch(id string) (int, error) { return 1, nil } // want `^fixed$`

type viaValue struct{ dep.Base }

func (viaValue) Name() string { return "x" } // want `^fixed$`

// A pointer method is promoted to the addressable embedded value.
func (*viaValue) Fetch(id string) (int, error) { return 1, nil } // want `^fixed$`

// A method promoted through another embedded field counts.
type deep struct{ viaPointer }

func (deep) Fetch(id string) (int, error) { return 2, nil } // want `^fixed$`

// Another signature is not an override: renaming it breaks nothing.
type differs struct{ *dep.Base }

func (differs) Fetch(id string, n int) (int, error) { return n, nil } // want `^not fixed$`

// A named field promotes nothing.
type named struct{ base *dep.Base }

func (named) Fetch(id string) (int, error) { return 0, nil } // want `^not fixed$`

// The embedded field may be generic; the signature still matches.
type gbase[T any] struct{}

func (gbase[T]) Produce() T { var zero T; return zero } // want `^not fixed$`

type gover[T any] struct{ gbase[T] }

func (gover[T]) Produce() T { var zero T; return zero } // want `^fixed$`

// The embedded type's method may be a field of function type: not a method.

type handler struct{ Run func() }

type embedsHandler struct{ handler }

func (embedsHandler) Run() {} // want `^not fixed$`

// A receiver that is not a struct has nothing to promote from.
type count int

func (count) Total() int { return 0 } // want `^not fixed$`

func (*count) Add(n int) {} // want `^not fixed$`

// A receiver written as an alias for a pointer is still the pointer.
type inner struct{}

func (*inner) Hello() int { return 0 } // want `^not fixed$`

type outer struct{ *inner }

type outerPtr = *outer

func (o outerPtr) Hello() int { return 1 } // want `^fixed$`
