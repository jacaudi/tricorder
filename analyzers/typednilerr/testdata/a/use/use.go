// Package use converts package decl's values to error, so the nonNil facts
// cross a package boundary.
package use

import (
	"errors"

	"a/decl"
)

func maybe() *decl.E { return nil }

func take(error) {}

func many(...error) {}

func pair(error, error) {}

// Clause 1: return x.

func returnParam(e *decl.E) error {
	return e // want `e has concrete type \*a/decl\.E and may be nil; a nil \*a/decl\.E stored in an error is a non-nil error, so err != nil is true; return a literal nil on the no-error path \(Google style: returning errors\)`
}

func returnMap(m decl.M) error {
	return m // want `m has concrete type a/decl\.M and may be nil`
}

func returnDeclared() error {
	var p *decl.E
	return p // want `p has concrete type \*a/decl\.E and may be nil`
}

func returnDeclaredThenSet() error {
	var p *decl.E // counts as an assignment of nil
	p = &decl.E{}
	return p // want `p has concrete type \*a/decl\.E and may be nil`
}

func returnAddressed() error {
	e := &decl.E{}
	p := &e
	_ = p
	return e // want `e has concrete type \*a/decl\.E and may be nil`
}

func returnLocal() error {
	e := maybe()
	return e // want `e has concrete type \*a/decl\.E and may be nil`
}

func returnSecond() (int, error) {
	e := maybe()
	return 0, e // want `e has concrete type \*a/decl\.E and may be nil`
}

func returnInLiteral() func() error {
	return func() error {
		return maybe() // want `maybe\(\) has concrete type \*a/decl\.E and may be nil`
	}
}

// Clause 2: return f().

func returnCall() error {
	return maybe() // want `maybe\(\) has concrete type \*a/decl\.E and may be nil`
}

func returnTuple() (error, error) {
	return decl.Two() // want `decl\.Two\(\) has concrete type \*a/decl\.E and may be nil`
}

func returnFind() (error, bool) {
	return decl.Find("k") // want `decl\.Find\("k"\) has concrete type \*a/decl\.E and may be nil`
}

// Clause 3: assignment, var and argument.

func assign(e *decl.E) (err error) {
	err = e // want `e has concrete type \*a/decl\.E and may be nil`
	return err
}

func assignTuple() (err error) {
	err, _ = decl.Find("k") // want `decl\.Find\("k"\) has concrete type \*a/decl\.E and may be nil`
	return err
}

func redeclare(err error) error {
	n, err := 0, maybe() // want `maybe\(\) has concrete type \*a/decl\.E and may be nil`
	_ = n
	return err
}

func varDecl(e *decl.E) error {
	var err error = e // want `e has concrete type \*a/decl\.E and may be nil`
	return err
}

func argument(e *decl.E) {
	take(e)            // want `e has concrete type \*a/decl\.E and may be nil`
	many(nil, e)       // want `e has concrete type \*a/decl\.E and may be nil`
	pair(decl.Two())   // want `decl\.Two\(\) has concrete type \*a/decl\.E and may be nil`
	_ = errors.Join(e) // want `e has concrete type \*a/decl\.E and may be nil`
	var errs []error
	errs = append(errs, e) // want `e has concrete type \*a/decl\.E and may be nil`
	many(errs...)
}

// Ignored: provably non-nil.

func literal() error { return &decl.E{} }

func allocated() error { return new(decl.E) }

func viaFact() error { return decl.New() }

func viaGenerated() error { return decl.Gen() }

func viaMethod(x *decl.E) (error, bool) { return x.Pair() }

func viaLocal(b bool) error {
	e := decl.New()
	if b {
		e = &decl.E{}
	}
	return e
}

func viaTupleFact() (error, int) {
	e, _ := decl.Two()
	return e, 0
}

func argumentFact() {
	take(decl.New())
	many(decl.Both())
}

// Ignored: guarded by x != nil.

func guarded() error {
	e := maybe()
	if e != nil {
		return e
	}
	return nil
}

func guardedConjunct(ok bool) error {
	if e := maybe(); e != nil && ok {
		take(e)
		return e
	}
	return nil
}

func guardedReversed() error {
	if e := maybe(); nil != e {
		return e
	}
	return nil
}

func guardedThenReassigned() error {
	e := maybe()
	if e != nil {
		take(e)
		e = maybe()
		return e // want `e has concrete type \*a/decl\.E and may be nil`
	}
	return nil
}

func unguardedElse() error {
	e := maybe()
	if e != nil {
		return nil
	} else {
		return e // want `e has concrete type \*a/decl\.E and may be nil`
	}
}

// Ignored: untyped nil, interface types and other non-conversions.

func untypedNil() error {
	take(nil)
	var err error = nil
	err = nil
	_ = err
	return nil
}

func iface(err error) error {
	take(err)
	return err
}

func valueType() error { return decl.V{} }

func notError() *decl.E { return maybe() }

func blank() {
	var _ error = (*decl.E)(nil) // the interface-satisfaction idiom
	take(error(maybe()))         // an explicit conversion is not a listed destination
}

func define() error {
	e := maybe() // e has type *decl.E: no conversion
	_ = e
	return nil
}
