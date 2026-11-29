package f

import "f/dep"

// A non-generic type satisfies an imported generic interface instantiated with int.
type intGetter struct{}

func (intGetter) GetValue() int { return 0 } // want `^fixed$`

var _ dep.Getter[int] = intGetter{}

// The result type differs from what the instantiation binds, or a parameter
// is added.
type badGetter struct{}

func (badGetter) GetValue(n int) int { return n } // want `^not fixed$`

// A local generic interface fixes a non-generic implementer's signature too.
type User struct{}

type Store[T any] interface {
	GetByID(id string) (T, error) // want `^not fixed$`
}

type userStore struct{}

func (userStore) GetByID(id string) (User, error) { return User{}, nil } // want `^fixed$`

var _ Store[User] = userStore{}

// A generic implementer binds the interface's parameter to its own.
type memStore[T any] struct{ m map[string]T }

func (memStore[T]) GetByID(id string) (T, error) { var zero T; return zero, nil } // want `^fixed$`

// A result that is not the bound type, or one extra result, is not the signature.
type wrongStore struct{}

func (wrongStore) GetByID(id string) (User, int) { return User{}, 0 } // want `^not fixed$`

// Every shape that can hold a type parameter is walked.
type Box[T any] struct{ v T }

type Other[T any] struct{ v T }

type intAlias = int

type Shapes[T comparable] interface {
	Ptr(p *T)           // want `^not fixed$`
	Slice(s []T)        // want `^not fixed$`
	Array(a [3]T)       // want `^not fixed$`
	Map(m map[T]T)      // want `^not fixed$`
	Chan(c chan<- T)    // want `^not fixed$`
	Func(fn func(T) T)  // want `^not fixed$`
	Named(b Box[T])     // want `^not fixed$`
	Variadic(vs ...T)   // want `^not fixed$`
	Pair(a, b T)        // want `^not fixed$`
	Aliased(l list[T])  // want `^not fixed$`
	Both(x T, b Box[T]) // want `^not fixed$`
}

// list is a generic alias; unaliased, it is a slice of its argument.
type list[T any] = []T

type ints struct{}

func (ints) Ptr(p *int)            {} // want `^fixed$`
func (ints) Slice(s []int)         {} // want `^fixed$`
func (ints) Array(a [3]int)        {} // want `^fixed$`
func (ints) Map(m map[int]int)     {} // want `^fixed$`
func (ints) Chan(c chan<- int)     {} // want `^fixed$`
func (ints) Func(fn func(int) int) {} // want `^fixed$`
func (ints) Named(b Box[int])      {} // want `^fixed$`
func (ints) Variadic(vs ...int)    {} // want `^fixed$`
func (ints) Pair(a, b int)         {} // want `^fixed$`

// An alias for the bound type binds like the type.
type aliased struct{}

func (aliased) Ptr(p *intAlias) {} // want `^fixed$`

// A shape that differs, or a binding that disagrees with an earlier one, does not match.
type wrong struct{}

func (wrong) Ptr(p int)                {} // want `^not fixed$`
func (wrong) Slice(s [2]int)           {} // want `^not fixed$`
func (wrong) Array(a [4]int)           {} // want `^not fixed$`
func (wrong) Map(m map[int]string)     {} // want `^not fixed$`
func (wrong) Chan(c <-chan int)        {} // want `^not fixed$`
func (wrong) Func(fn func(int) string) {} // want `^not fixed$`
func (wrong) Named(b Other[int])       {} // want `^not fixed$`
func (wrong) Variadic(vs []int)        {} // want `^not fixed$`
func (wrong) Pair(a int, b string)     {} // want `^not fixed$`

// A generic named type in the interface against a type that is not named.
type scalar struct{}

func (scalar) Named(b int) {} // want `^not fixed$`

// An alias for a pointer, or a slice written through the generic alias, is
// the shape it stands for.
type intPtr = *int

type aliasShapes struct{}

func (aliasShapes) Ptr(p intPtr)    {} // want `^fixed$`
func (aliasShapes) Aliased(l []int) {} // want `^fixed$`

// A binding made by one parameter holds for the type arguments of another.
type bothInts struct{}

func (bothInts) Both(x int, b Box[int]) {} // want `^fixed$`

type bothMixed struct{}

func (bothMixed) Both(x int, b Box[string]) {} // want `^not fixed$`

// A different number of results is not the signature.
type shortStore struct{}

func (shortStore) GetByID(id string) User { return User{} } // want `^not fixed$`

// A bound type must satisfy its parameter's constraint, or the interface does
// not instantiate with it (Go spec: Instantiations). A parameter the method
// leaves unbound keeps the match.
type text interface {
	String() string // want `^not fixed$`
}

type Labeler[T text] interface {
	Label(v T) // want `^not fixed$`
}

type label struct{}

func (label) String() string { return "" } // want `^fixed$`

type labelLabeler struct{}

func (labelLabeler) Label(v label) {} // want `^fixed$`

type intLabeler struct{}

func (intLabeler) Label(v int) {} // want `^not fixed$`

type Putter[K text, V any] interface {
	Put(k K) // want `^not fixed$`
}

type intPutter struct{}

func (intPutter) Put(k int) {} // want `^fixed$`
