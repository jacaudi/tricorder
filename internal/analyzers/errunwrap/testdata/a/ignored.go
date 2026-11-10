package a

import (
	"errors"
	"os"
)

// Unwrap() error on T.
type withUnwrap struct{ err error }

func (w withUnwrap) Error() string { return "with" }
func (w withUnwrap) Unwrap() error { return w.err }

// Unwrap on *T, Error on T.
type ptrUnwrap struct{ err error }

func (p ptrUnwrap) Error() string  { return "ptr" }
func (p *ptrUnwrap) Unwrap() error { return p.err }

// Unwrap() []error.
type joined struct{ errs []error }

func (j joined) Error() string   { return "joined" }
func (j joined) Unwrap() []error { return j.errs }

// Is(error) bool and As(any) bool are what errors.Is and errors.As call, so
// either one reaches the cause.
type isOnly struct{ err error }

func (i isOnly) Error() string        { return "is" }
func (i isOnly) Is(target error) bool { return errors.Is(i.err, target) }

type asOnly struct{ err error }

func (a *asOnly) Error() string      { return "as" }
func (a *asOnly) As(target any) bool { return errors.As(a.err, target) }

// An Unwrap promoted from an embedded field is in the method set.
type pathWrapper struct {
	*os.PathError
	extra string
}

func (p pathWrapper) Error() string { return p.extra }

// A field of the type itself is a link, not a cause.
type chainErr struct {
	msg  string
	next *chainErr
}

func (c *chainErr) Error() string { return c.msg }

type listErr[T any] struct {
	val  T
	next *listErr[T]
}

func (l *listErr[T]) Error() string { return "list" }

// Non-struct error types.
type codeErr int

func (c codeErr) Error() string { return "code" }

type errList []error

func (l errList) Error() string { return "list" }

// No declared Error method: an embedded error's is promoted, and a method
// with another signature is not Error() string.
type embedOnly struct{ error }

type notErr struct{ err error }

func (n notErr) Error() int { return 0 }

// No cause field.
type plain struct{ msg string }

func (p plain) Error() string { return p.msg }

// An alias declares no new type.
type aliasErr = ValueErr

// An interface is not a struct.
type causer interface {
	error
	Cause() error
}
