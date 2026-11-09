// Package one holds the generics the geninst fixture judges. Everything under
// internal/ is non-importable, so exported generics are judged too. The
// package has a test file, so every declaration is also type-checked as a test
// variant.
package one

// Box is instantiated once, from useBox. Its methods use the receiver's own
// type parameter, one of them under another name, in signatures and bodies.
type Box[T any] struct{ v T }

func (b Box[T]) Get() T { return b.v }

func (b Box[U]) Copy() Box[U] { return Box[U]{b.v} }

func (b *Box[T]) Set(v T) { *b = Box[T]{v} }

func useBox() {
	var b Box[int]
	b.Set(1)
	_ = b.Get()
}

// Walk is recursive; its instantiation inside itself is not a second type.
func Walk[T any](xs []T, n int) {
	if n > 0 {
		Walk(xs, n-1)
	}
}

func callWalk() { Walk([]string{"x"}, 1) }

// Pair has two type parameters: [int, string] is one list.
func Pair[K comparable, V any](k K, v V) map[K]V { return map[K]V{k: v} }

func callPair() { _ = Pair(1, "a") }

// both is instantiated once inferred and once explicitly, with one list.
func both[T any](x T) T { return x }

func callBoth() {
	_ = both[int](1)
	_ = both(2)
}

// twice has two lists.
func twice[T any](x T) T { return x }

func callTwice() {
	_ = twice(1)
	_ = twice("a")
}

// inner is instantiated only from inside outer, with outer's type parameter.
func inner[T any](x T) T { return x }

func outer[T any](x T) T { return inner(x) }

func callOuter() { _ = outer(1) }

// mixed is instantiated with int and from inside outerMixed.
func mixed[T any](x T) T { return x }

func outerMixed[T any](x T) T { return mixed(x) }

func callMixed() {
	_ = mixed(1)
	_ = outerMixed(1)
	_ = outerMixed("a")
}

// The viaX generics are instantiated only from holder, each with an argument
// that holds holder's type parameter in another position.
func viaPtr[X any]()   {}
func viaMap[X any]()   {}
func viaFunc[X any]()  {}
func viaNamed[X any]() {}
func viaLocal[X any]() {}

type wrapper[X any] struct{}

// holder is never instantiated.
func holder[T any]() {
	viaPtr[*T]()
	viaMap[map[string]T]()
	viaFunc[func(T)]()
	viaNamed[wrapper[T]]()
	type local struct{ v T }
	viaLocal[local]()
}

// zero has no instantiation.
func zero[T any]() {}

// cell is instantiated once, through an alias.
type cell[T any] struct{}

type IntCell = cell[int]

// Shared is instantiated with int here, from package two and from one_test.go.
func Shared[T any](x T) T { return x }

func callShared() { _ = Shared(1) }

// Thing is a type of this package, used as a type argument.
type Thing struct{}

// ownArg is instantiated once, with a type of its own package.
func ownArg[T any]() {}

func callOwnArg() { ownArg[Thing]() }

// ownTest is instantiated once, from the test file, with a type of its own
// package: the test variant's Thing is another types.Object.
func ownTest[T any]() {}

// Qual is instantiated once, from package two, with two's type.
func Qual[T any]() {}

// viaTest is instantiated with int here and with string in one_test.go.
func viaTest[T any]() {}

func callViaTest() { viaTest[int]() }

// viaGen is instantiated with int here and with string in gen.go.
func viaGen[T any]() {}

func callViaGen() { viaGen[int]() }

// node names its own type parameter in its own declaration.
type node[T any] struct{ next *node[T] }

func useNode() { var _ node[int] }

// viaErr is instantiated with a predeclared type, which has no package.
func viaErr[T any]() {}

func callViaErr() { viaErr[error]() }

func viaRec[X any]() {}

// holderRec is never instantiated; its local type refers to itself.
func holderRec[T any]() {
	type rec struct {
		next *rec
		v    T
	}
	viaRec[rec]()
}

// SameName is instantiated, from package three, with two types named alike in
// two packages named alike: their paths differ, so there are two lists.
func SameName[T any]() {}

// duo is instantiated with [int, string]; its methods name its own type
// parameters in another order (swap) and shape (same), so duo[V, K] and
// duo[K, K] are instantiations with other types.
type duo[K, V any] struct {
	k K
	v V
}

func (d duo[K, V]) swap() duo[V, K] { return duo[V, K]{d.v, d.k} }

func (d duo[K, V]) same() duo[K, K] { return duo[K, K]{d.k, d.k} }

func useDuo() {
	_ = duo[int, string]{}.swap()
	_ = duo[int, string]{}.same()
}

// swapFn calls itself with its type parameters swapped: swapFn[B, A] is an
// instantiation with other types.
func swapFn[A, B any](a A, b B, n int) {
	if n > 0 {
		swapFn(b, a, n-1)
	}
}

func callSwapFn() { swapFn(1, "a", 2) }

// idPair has methods that name its own type parameters in order only
// (idPair[K, V]), which is no other instantiation: reported.
type idPair[K, V any] struct {
	k K
	v V
}

func (p idPair[K, V]) clone() idPair[K, V] { return p }

func useIDPair() { _ = idPair[int, string]{}.clone() }

// idFn calls itself with its type parameters in order: reported.
func idFn[A, B any](a A, b B, n int) {
	if n > 0 {
		idFn(a, b, n-1)
	}
}

func callIDFn() { idFn(1, "a", 2) }
