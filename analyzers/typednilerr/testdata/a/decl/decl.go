// Package decl declares the error types and functions package use converts.
// Its want comments carry the nonNil facts and the declaration clause.
package decl

// E is an error type with a pointer receiver.
type E struct{}

func (*E) Error() string { return "e" }

// V is an error type with a value receiver; it has no nil value.
type V struct{}

func (V) Error() string { return "v" }

// M is an error type with a nil value that is not a pointer.
type M map[string]string

func (M) Error() string { return "m" }

// P is a struct whose pointer implements error.
type P struct{}

func (*P) Error() string { return "p" }

func keep(**E) {}

// Declaration clause.

func New() *E { // want New:`nonNil\[0\]` `New returns the concrete error type \*E; return error, so a nil \*E can never become a non-nil error \(Google style: returning errors\)`
	return &E{}
}

func Value() V { // want `Value returns the concrete error type V; return error \(Google style: returning errors\)`
	return V{}
}

func Map() M { // want `Map returns the concrete error type M; return error, so a nil M can never become a non-nil error \(Google style: returning errors\)`
	return nil
}

func Struct() P { // want `Struct returns the concrete error type P; return error \(Google style: returning errors\)`
	return P{}
}

func (*E) Clone() (int, *E) { // want Clone:`nonNil\[1\]` `Clone returns the concrete error type \*E; return error`
	return 0, new(E)
}

func Find(k string) (*E, bool) { // last result bool: not reported
	if k == "" {
		return nil, false
	}
	return &E{}, true
}

func (*E) Pair() (*E, bool) { // want Pair:`nonNil\[0\]`
	return &E{}, true
}

func Two() (*E, *E) { // want Two:`nonNil\[0\]` `Two returns the concrete error type \*E`
	return &E{}, nil
}

func Both() (*E, *E) { // want Both:`nonNil\[0 1\]` `Both returns the concrete error type \*E`
	return &E{}, new(E)
}

func Iface() error { return nil }

func Zero[T error]() T { // a type parameter is not a concrete type
	var t T
	return t
}

type inner struct{}

func (inner) Make() *E { return nil } // exported method of an unexported type

func build() *E { return nil } // unexported

// Facts.

func wrap() *E { // want wrap:`nonNil\[0\]`
	return lit() // declared below: the fixed point does not depend on order
}

func lit() *E { // want lit:`nonNil\[0\]`
	return &E{}
}

func alloc() *E { // want alloc:`nonNil\[0\]`
	return new(E)
}

func spread() (*E, *E) { // want spread:`nonNil\[0\]`
	return Two()
}

func pick(b bool) *E { // want pick:`nonNil\[0\]`
	switch {
	case b:
		return New()
	default:
		return wrap()
	}
}

func local(b bool) *E { // want local:`nonNil\[0\]`
	e := &E{}
	if b {
		e = alloc()
	}
	return e
}

func chain() *E { // want chain:`nonNil\[0\]`
	e := lit()
	f := e
	return f
}

func split() *E { // want split:`nonNil\[0\]`
	a, _ := Two()
	return a
}

func outer() *E { // want outer:`nonNil\[0\]`
	f := func() *E { return nil } // a nested literal's return is its own
	_ = f
	return &E{}
}

func panics() *E { // want panics:`nonNil\[0\]`
	panic("no return statement, so no nil return")
}

// No fact.

func mixed(b bool) *E {
	if b {
		return nil
	}
	return &E{}
}

func reassigned(b bool) *E {
	e := &E{}
	if b {
		e = nil
	}
	return e
}

func addressed() *E {
	e := &E{}
	keep(&e)
	return e
}

func declared() *E {
	var p *E // no initializer: counts as an assignment of nil
	p = &E{}
	return p
}

func bare() (e *E) {
	e = &E{}
	return
}

func second() *E {
	_, b := Two()
	return b
}

func param(e *E) *E { return e }

func captured() *E {
	e := &E{}
	func() { e = nil }()
	return e
}

func recursive(n int) *E { // the fixed point starts from no facts
	if n > 0 {
		return recursive(n - 1)
	}
	return &E{}
}

func value() V { return V{} } // V has no nil value

func mapped() M { return M{} } // M{} is not one of the provable forms
