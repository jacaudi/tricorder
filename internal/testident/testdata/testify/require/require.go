// Package require stubs the parts of testify's require that the testident
// and oncefunc testdata use. Every function stops the test on failure.
package require

// TestingT is the interface require's functions accept.
type TestingT interface {
	Errorf(format string, args ...any)
	FailNow()
}

// NoError stops the test when err is not nil.
func NoError(t TestingT, err error, msgAndArgs ...any) {}
