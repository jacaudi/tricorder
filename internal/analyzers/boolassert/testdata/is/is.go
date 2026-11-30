// Package is stubs the parts of github.com/matryer/is that the boolassert
// testdata uses.
package is

// T is what an I reports through.
type T interface {
	Fail()
	FailNow()
}

// I is the assertion type.
type I struct{ t T }

// New returns an I for t.
func New(t T) *I { return &I{t: t} }

// True fails the test when expression is false.
func (is *I) True(expression bool) {}

// Equal fails the test when a and b differ.
func (is *I) Equal(a, b any) {}
