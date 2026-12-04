// Package assert stubs the parts of testify's assert that the testident,
// oncefunc, errstrcmp, txrollback and boolassert testdata use. Only
// FailNow and FailNowf stop the test.
package assert

// TestingT is the interface assert's functions accept: it cannot stop a test.
type TestingT interface {
	Errorf(format string, args ...any)
}

// FailNow stops the test.
func FailNow(t TestingT, failure string, msgAndArgs ...any) bool { return false }

// FailNowf stops the test.
func FailNowf(t TestingT, failure, msg string, args ...any) bool { return false }

// NoError marks the test failed when err is not nil.
func NoError(t TestingT, err error, msgAndArgs ...any) bool { return false }

// Error marks the test failed when err is nil.
func Error(t TestingT, err error, msgAndArgs ...any) bool { return false }

// Errorf marks the test failed when err is nil.
func Errorf(t TestingT, err error, msg string, args ...any) bool { return false }

// ErrorIs marks the test failed when err does not wrap target.
func ErrorIs(t TestingT, err error, target error, msgAndArgs ...any) bool { return false }

// ErrorIsf marks the test failed when err does not wrap target.
func ErrorIsf(t TestingT, err error, target error, msg string, args ...any) bool { return false }

// ErrorAs marks the test failed when no error in err's chain matches target.
func ErrorAs(t TestingT, err error, target any, msgAndArgs ...any) bool { return false }

// ErrorAsf marks the test failed when no error in err's chain matches target.
func ErrorAsf(t TestingT, err error, target any, msg string, args ...any) bool { return false }

// EqualError marks the test failed when theError's text is not errString.
func EqualError(t TestingT, theError error, errString string, msgAndArgs ...any) bool { return false }

// ErrorContains marks the test failed when theError's text does not contain
// contains.
func ErrorContains(t TestingT, theError error, contains string, msgAndArgs ...any) bool { return false }

// EqualErrorf marks the test failed when theError's text is not errString.
func EqualErrorf(t TestingT, theError error, errString, msg string, args ...any) bool { return false }

// ErrorContainsf marks the test failed when theError's text does not contain
// contains.
func ErrorContainsf(t TestingT, theError error, contains, msg string, args ...any) bool { return false }

// Contains marks the test failed when s does not contain contains.
func Contains(t TestingT, s, contains any, msgAndArgs ...any) bool { return false }

// Containsf marks the test failed when s does not contain contains.
func Containsf(t TestingT, s, contains any, msg string, args ...any) bool { return false }

// NotContains marks the test failed when s contains contains.
func NotContains(t TestingT, s, contains any, msgAndArgs ...any) bool { return false }

// NotContainsf marks the test failed when s contains contains.
func NotContainsf(t TestingT, s, contains any, msg string, args ...any) bool { return false }

// Equal marks the test failed when expected and actual are not equal.
func Equal(t TestingT, expected, actual any, msgAndArgs ...any) bool { return false }

// Equalf marks the test failed when expected and actual are not equal.
func Equalf(t TestingT, expected, actual any, msg string, args ...any) bool { return false }

// NotEqual marks the test failed when expected and actual are equal.
func NotEqual(t TestingT, expected, actual any, msgAndArgs ...any) bool { return false }

// NotEqualf marks the test failed when expected and actual are equal.
func NotEqualf(t TestingT, expected, actual any, msg string, args ...any) bool { return false }

// Assertions holds the TestingT the methods report to.
type Assertions struct{ t TestingT }

// New returns an Assertions for t.
func New(t TestingT) *Assertions { return &Assertions{t: t} }

// FailNow stops the test.
func (a *Assertions) FailNow(failure string, msgAndArgs ...any) bool { return false }

// NoError marks the test failed when err is not nil.
func (a *Assertions) NoError(err error, msgAndArgs ...any) bool { return false }

// Contains marks the test failed when s does not contain contains.
func (a *Assertions) Contains(s, contains any, msgAndArgs ...any) bool { return false }

// Containsf marks the test failed when s does not contain contains.
func (a *Assertions) Containsf(s, contains any, msg string, args ...any) bool { return false }

// NotContains marks the test failed when s contains contains.
func (a *Assertions) NotContains(s, contains any, msgAndArgs ...any) bool { return false }

// NotContainsf marks the test failed when s contains contains.
func (a *Assertions) NotContainsf(s, contains any, msg string, args ...any) bool { return false }

// Equal marks the test failed when expected and actual are not equal.
func (a *Assertions) Equal(expected, actual any, msgAndArgs ...any) bool { return false }

// Equalf marks the test failed when expected and actual are not equal.
func (a *Assertions) Equalf(expected, actual any, msg string, args ...any) bool { return false }

// NotEqual marks the test failed when expected and actual are equal.
func (a *Assertions) NotEqual(expected, actual any, msgAndArgs ...any) bool { return false }

// NotEqualf marks the test failed when expected and actual are equal.
func (a *Assertions) NotEqualf(expected, actual any, msg string, args ...any) bool { return false }

// EqualError marks the test failed when theError's text is not errString.
func (a *Assertions) EqualError(theError error, errString string, msgAndArgs ...any) bool {
	return false
}

// ErrorContains marks the test failed when theError's text does not contain
// contains.
func (a *Assertions) ErrorContains(theError error, contains string, msgAndArgs ...any) bool {
	return false
}

// EqualErrorf marks the test failed when theError's text is not errString.
func (a *Assertions) EqualErrorf(theError error, errString, msg string, args ...any) bool {
	return false
}

// ErrorContainsf marks the test failed when theError's text does not contain
// contains.
func (a *Assertions) ErrorContainsf(theError error, contains, msg string, args ...any) bool {
	return false
}

// True marks the test failed when value is false.
func True(t TestingT, value bool, msgAndArgs ...any) bool { return false }

// True marks the test failed when value is false.
func (a *Assertions) True(value bool, msgAndArgs ...any) bool { return false }

// False marks the test failed when value is true.
func False(t TestingT, value bool, msgAndArgs ...any) bool { return false }

// False marks the test failed when value is true.
func (a *Assertions) False(value bool, msgAndArgs ...any) bool { return false }
