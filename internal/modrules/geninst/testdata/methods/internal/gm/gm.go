// Package gm declares generic methods, all in a non-importable package.
package gm

type Box[T any] struct{ v T }

// Map is instantiated once, with string, inferred.
func (b Box[T]) Map[U any](f func(T) U) U { return f(b.v) }

// PtrMap has a pointer receiver.
func (b *Box[T]) PtrMap[U any](u U) U { return u }

// Rec instantiates itself with its own type parameter.
func (b Box[T]) Rec[U any](u U) U { return b.Rec(u) }

func (b Box[T]) Twice[U any](u U) U { return u }

// Inner is instantiated only from Outer, with Outer's type parameter.
func (b Box[T]) Inner[U any](u U) U { return u }

func (b Box[T]) Outer[V any](v V) V { return b.Inner(v) }

// Unused is never instantiated.
func (b Box[T]) Unused[U any](u U) U { return u }

type Pair[K, V any] struct {
	k K
	v V
}

// With returns a Pair with another second type parameter: Pair[K, W] holds the
// receiver's K and With's own W.
func (p Pair[K, V]) With[W any](w W) Pair[K, W] { return Pair[K, W]{p.k, w} }

func use() {
	b := Box[int]{}
	_ = b.Map(func(i int) string { return "" })
	_ = b.PtrMap(1)
	_ = b.Rec(1)
	_ = b.Twice(1)
	_ = b.Twice("a")
	_ = b.Outer(1)
	_ = Pair[int, string]{}.With(true)
}

// S is a plain type with generic methods declared through an alias of it.
type S struct{}

// A is an alias of S: a method on A or *A is a method of S.
type A = S

func (A) AM[U any](u U) U { return u }

func (*A) PM[U any](u U) U { return u }

func useAlias() {
	_ = S{}.AM(1)
	_ = (&S{}).PM("s")
}

// P is an alias of a pointer to S: a method on P is a method of S.
type P = *S

func (P) PP[U any](u U) U { return u }

func usePtrAlias() { _ = (&S{}).PP(true) }
