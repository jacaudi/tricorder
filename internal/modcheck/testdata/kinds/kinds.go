// Package kinds declares one type of each kind D240 and D241 judge.
package kinds

// Method is an exported interface with a method.
type Method interface{ M() }

// Embeds has a method only through an embedded interface.
type Embeds interface{ Method }

type secret interface{ M() }

// Alias names Method; an alias is not a named type.
type Alias = Method

// Gen is generic.
type Gen[T any] interface{ M(T) }

// Constraint has a method and a type term.
type Constraint interface {
	~int
	M()
}

// Union has type terms and no method.
type Union interface{ ~int | ~string }

// Empty has no method.
type Empty interface{}

// Struct is not an interface.
type Struct struct{}

// Func is not an interface.
type Func func()

// Do declares an interface in a function body and a type parameter whose
// constraint has a method.
func Do[Q interface{ M() }]() {
	type Local interface{ M() }
	var _ Local
}

// Adjusted is declared in a non-test file that a //line directive prints as a
// test file.
//
//line adjusted_test.go:1
type Adjusted interface{ M() }
