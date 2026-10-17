// Package require stubs the parts of testify's require that the testident,
// oncefunc and errstrcmp testdata use. Every function stops the test on
// failure.
package require

// TestingT is the interface require's functions accept.
type TestingT interface {
	Errorf(format string, args ...any)
	FailNow()
}

// NoError stops the test when err is not nil.
func NoError(t TestingT, err error, msgAndArgs ...any) {}

// EqualError stops the test when theError's text is not errString.
func EqualError(t TestingT, theError error, errString string, msgAndArgs ...any) {}

// ErrorContains stops the test when theError's text does not contain
// contains.
func ErrorContains(t TestingT, theError error, contains string, msgAndArgs ...any) {}

// EqualErrorf stops the test when theError's text is not errString.
func EqualErrorf(t TestingT, theError error, errString, msg string, args ...any) {}

// ErrorContainsf stops the test when theError's text does not contain
// contains.
func ErrorContainsf(t TestingT, theError error, contains, msg string, args ...any) {}

// Assertions holds the TestingT the methods report to.
type Assertions struct{ t TestingT }

// New returns an Assertions for t.
func New(t TestingT) *Assertions { return &Assertions{t: t} }

// EqualError stops the test when theError's text is not errString.
func (a *Assertions) EqualError(theError error, errString string, msgAndArgs ...any) {}

// ErrorContains stops the test when theError's text does not contain
// contains.
func (a *Assertions) ErrorContains(theError error, contains string, msgAndArgs ...any) {}

// EqualErrorf stops the test when theError's text is not errString.
func (a *Assertions) EqualErrorf(theError error, errString, msg string, args ...any) {}

// ErrorContainsf stops the test when theError's text does not contain
// contains.
func (a *Assertions) ErrorContainsf(theError error, contains, msg string, args ...any) {}
