// Package kinds has interfaces of the kinds the rule skips, each used inside.
package kinds

// Gen is generic.
type Gen[T any] interface{ A(T) }

// Constraint has a type term.
type Constraint interface {
	~int
	A()
}

// Number has type terms and no method.
type Number interface{ ~int | ~string }

// Empty has no method.
type Empty interface{}

// Alias is an alias of an interface literal.
type Alias = interface{ A() }

type secret interface{ A() }

func use[T Constraint, N Number](Gen[int], T, N, Empty, Alias, secret) {
	type Local interface{ A() }
	var _ Local
}
