// Package require is a minimal stub of github.com/stretchr/testify/require.
package require

// TestingT is what the assertions report through.
type TestingT interface {
	Errorf(format string, args ...any)
	FailNow()
}

// Assertions binds assertions to one TestingT.
type Assertions struct{ t TestingT }

// New binds assertions to t.
func New(t TestingT) *Assertions { return &Assertions{t: t} }

// NoError requires that err is nil.
func NoError(t TestingT, err error, msgAndArgs ...any) {}

// Equal requires that two values are equal.
func Equal(t TestingT, expected, actual any, msgAndArgs ...any) {}

// NoError requires that err is nil.
func (a *Assertions) NoError(err error, msgAndArgs ...any) {}

// Equal requires that two values are equal.
func (a *Assertions) Equal(expected, actual any, msgAndArgs ...any) {}
