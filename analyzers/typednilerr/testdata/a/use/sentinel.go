package use

import "a/decl"

// Package-level variables: an unexported one is provably non-nil when every
// assignment to it in the package is one of the non-nil forms and its address
// is never taken.

var (
	errSentinel  = &decl.E{} // never reassigned
	errSetLater  = &decl.E{} // reassigned non-nil in a function literal
	errFromLocal = &decl.E{} // reassigned from a provably non-nil local
	errReset     = &decl.E{} // reassigned to nil in reset
	errAddressed = &decl.E{} // address taken in addressed
	errNoInit    *decl.E     // no initializer: an assignment of nil
	ErrExported  = &decl.E{} // exported: another package may assign it
)

func init() { errNoInit = &decl.E{} }

func setLater() { func() { errSetLater = new(decl.E) }() }

func setFromLocal() {
	e := decl.New()
	errFromLocal = e
}

func reset() { errReset = nil }

func addressed() **decl.E { return &errAddressed }

func sentinels() error {
	take(errSentinel)
	take(errSetLater)
	take(errFromLocal)
	take(errReset)     // want `errReset has concrete type \*a/decl\.E and may be nil`
	take(errAddressed) // want `errAddressed has concrete type \*a/decl\.E and may be nil`
	take(errNoInit)    // want `errNoInit has concrete type \*a/decl\.E and may be nil`
	take(ErrExported)  // want `ErrExported has concrete type \*a/decl\.E and may be nil`
	return errSentinel
}

func viaSentinel() *decl.E { // want viaSentinel:`nonNil\[0\]`
	return errSentinel
}

func returnViaSentinel() error { return viaSentinel() }
