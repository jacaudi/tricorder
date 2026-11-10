package a

import (
	"fmt"
	"os"
)

// A named cause field, with a value Error receiver.
type ValueErr struct { // want `^error type ValueErr holds a cause in field Err but has no Unwrap method; add Unwrap\(\) error \(or \[\]error\) so errors.Is and errors.As reach it \(Effective Go: errors\)$`
	Op  string
	Err error
}

func (e ValueErr) Error() string { return e.Op + ": " + e.Err.Error() }

// An embedded cause, with a pointer Error receiver.
type ptrErr struct { // want `error type ptrErr holds a cause in field error but`
	error
	code int
}

func (e *ptrErr) Error() string { return fmt.Sprint(e.code) }

type multiErr struct{ errs []error } // want `error type multiErr holds a cause in field errs but`

func (m multiErr) Error() string { return fmt.Sprint(len(m.errs)) }

// A field of a concrete type that implements error.
type pathErr struct{ path *os.PathError } // want `error type pathErr holds a cause in field path but`

func (p *pathErr) Error() string { return p.path.Op }

// Of two cause fields, the first is named.
type twoCauses struct{ first, second error } // want `error type twoCauses holds a cause in field first but`

func (t twoCauses) Error() string { return "two" }

// An Unwrap method that errors.Unwrap does not call.
type badUnwrap struct{ err error } // want `error type badUnwrap holds a cause in field err but`

func (b badUnwrap) Error() string         { return "bad" }
func (b badUnwrap) Unwrap() *os.PathError { return nil }

// An Is that errors.Is does not call (wrong signature).
type badIs struct{ err error } // want `error type badIs holds a cause in field err but`

func (b badIs) Error() string { return "bad" }
func (b badIs) Is() bool      { return false }

type genericErr[T any] struct { // want `error type genericErr holds a cause in field err but`
	val T
	err error
}

func (g genericErr[T]) Error() string { return fmt.Sprint(g.val) }
