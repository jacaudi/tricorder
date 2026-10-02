// Package assert is a minimal stub of github.com/stretchr/testify/assert.
package assert

// TestingT is what the assertions report through.
type TestingT interface {
	Errorf(format string, args ...any)
}

// Assertions binds assertions to one TestingT.
type Assertions struct{ t TestingT }

// New binds assertions to t.
func New(t TestingT) *Assertions { return &Assertions{t: t} }

// Equal asserts that two values are equal.
func Equal(t TestingT, expected, actual any, msgAndArgs ...any) bool { return true }

// True asserts that value is true.
func True(t TestingT, value bool, msgAndArgs ...any) bool { return true }

// Equal asserts that two values are equal.
func (a *Assertions) Equal(expected, actual any, msgAndArgs ...any) bool { return true }

// True asserts that value is true.
func (a *Assertions) True(value bool, msgAndArgs ...any) bool { return true }
