// Package require stubs the parts of testify's require that the testident,
// oncefunc, errstrcmp, txrollback, boolassert and lockdefer testdata use. Every
// function stops the test on failure.
package require

// TestingT is the interface require's functions accept.
type TestingT interface {
	Errorf(format string, args ...any)
	FailNow()
}

// Fail stops the test.
func Fail(t TestingT, failureMessage string, msgAndArgs ...any) {}

// FailNow stops the test.
func FailNow(t TestingT, failure string, msgAndArgs ...any) {}

// NoError stops the test when err is not nil.
func NoError(t TestingT, err error, msgAndArgs ...any) {}

// Error stops the test when err is nil.
func Error(t TestingT, err error, msgAndArgs ...any) {}

// Errorf stops the test when err is nil.
func Errorf(t TestingT, err error, msg string, args ...any) {}

// ErrorIs stops the test when err does not wrap target.
func ErrorIs(t TestingT, err error, target error, msgAndArgs ...any) {}

// ErrorIsf stops the test when err does not wrap target.
func ErrorIsf(t TestingT, err error, target error, msg string, args ...any) {}

// ErrorAs stops the test when no error in err's chain matches target.
func ErrorAs(t TestingT, err error, target any, msgAndArgs ...any) {}

// ErrorAsf stops the test when no error in err's chain matches target.
func ErrorAsf(t TestingT, err error, target any, msg string, args ...any) {}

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

// Contains stops the test when s does not contain contains.
func Contains(t TestingT, s, contains any, msgAndArgs ...any) {}

// Containsf stops the test when s does not contain contains.
func Containsf(t TestingT, s, contains any, msg string, args ...any) {}

// NotContains stops the test when s contains contains.
func NotContains(t TestingT, s, contains any, msgAndArgs ...any) {}

// NotContainsf stops the test when s contains contains.
func NotContainsf(t TestingT, s, contains any, msg string, args ...any) {}

// Equal stops the test when expected and actual are not equal.
func Equal(t TestingT, expected, actual any, msgAndArgs ...any) {}

// Equalf stops the test when expected and actual are not equal.
func Equalf(t TestingT, expected, actual any, msg string, args ...any) {}

// NotEqual stops the test when expected and actual are equal.
func NotEqual(t TestingT, expected, actual any, msgAndArgs ...any) {}

// NotEqualf stops the test when expected and actual are equal.
func NotEqualf(t TestingT, expected, actual any, msg string, args ...any) {}

// Assertions holds the TestingT the methods report to.
type Assertions struct{ t TestingT }

// New returns an Assertions for t.
func New(t TestingT) *Assertions { return &Assertions{t: t} }

// Contains stops the test when s does not contain contains.
func (a *Assertions) Contains(s, contains any, msgAndArgs ...any) {}

// Containsf stops the test when s does not contain contains.
func (a *Assertions) Containsf(s, contains any, msg string, args ...any) {}

// NotContains stops the test when s contains contains.
func (a *Assertions) NotContains(s, contains any, msgAndArgs ...any) {}

// NotContainsf stops the test when s contains contains.
func (a *Assertions) NotContainsf(s, contains any, msg string, args ...any) {}

// Equal stops the test when expected and actual are not equal.
func (a *Assertions) Equal(expected, actual any, msgAndArgs ...any) {}

// Equalf stops the test when expected and actual are not equal.
func (a *Assertions) Equalf(expected, actual any, msg string, args ...any) {}

// NotEqual stops the test when expected and actual are equal.
func (a *Assertions) NotEqual(expected, actual any, msgAndArgs ...any) {}

// NotEqualf stops the test when expected and actual are equal.
func (a *Assertions) NotEqualf(expected, actual any, msg string, args ...any) {}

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

// True stops the test when value is false.
func True(t TestingT, value bool, msgAndArgs ...any) {}

// True stops the test when value is false.
func (a *Assertions) True(value bool, msgAndArgs ...any) {}

// False stops the test when value is true.
func False(t TestingT, value bool, msgAndArgs ...any) {}

// False stops the test when value is true.
func (a *Assertions) False(value bool, msgAndArgs ...any) {}
