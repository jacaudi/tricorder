// Package assert stubs the parts of testify's assert that the testident and
// oncefunc testdata use. Only FailNow and FailNowf stop the test.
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

// Assertions holds the TestingT the methods report to.
type Assertions struct{ t TestingT }

// New returns an Assertions for t.
func New(t TestingT) *Assertions { return &Assertions{t: t} }

// FailNow stops the test.
func (a *Assertions) FailNow(failure string, msgAndArgs ...any) bool { return false }

// NoError marks the test failed when err is not nil.
func (a *Assertions) NoError(err error, msgAndArgs ...any) bool { return false }
