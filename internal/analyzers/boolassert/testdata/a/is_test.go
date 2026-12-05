package a

import (
	"slices"
	"strings"
	"testing"

	"github.com/matryer/is"
)

func TestIs(t *testing.T) {
	c := is.New(t)
	got, want, s, x, ok := 1, 2, "x", "y", true
	var xs []string
	var err error

	c.True(got == want)               // want `^c\.True on an == comparison prints no value when it fails; use c\.Equal \(Go code review: useful test failures\)$`
	c.True(got != want)               // want `^c\.True on a != comparison prints no value when it fails; use an if that calls t\.Fatalf with both values \(Go code review: useful test failures\)$`
	c.True(strings.Contains(s, "y"))  // want `^c\.True on strings\.Contains prints no value when it fails; use an if that calls t\.Fatalf with the values \(Go code review: useful test failures\)$`
	c.True(strings.HasPrefix(s, "y")) // want `^c\.True on strings\.HasPrefix prints no value when it fails; use an if that calls t\.Fatalf with the values`
	c.True(!strings.Contains(s, "y")) // want `^c\.True on strings\.Contains prints no value when it fails; use an if that calls t\.Fatalf with the values`
	c.True(slices.Contains(xs, "y"))  // want `^c\.True on slices\.Contains prints no value when it fails; use an if that calls t\.Fatalf with the values`
	c.True(!strings.HasSuffix(s, x))  // want `^c\.True on strings\.HasSuffix prints no value when it fails; use an if that calls t\.Fatalf with the values \(Go code review: useful test failures\)$`
	c.True(!slices.Contains(xs, ".") && !slices.Contains(xs, "..")) // want `^c\.True on an && condition prints no value when it fails; use one assertion per condition, which is safe with is\.New, whose assertions stop at the first failure, but not with is\.NewRelaxed \(Go code review: useful test failures\)$`
	c.True((got == want))             // want `^c\.True on an == comparison`

	// A % in the argument's source text prints garbled.
	c.True(len("50%") > 0)                    // want `^c\.True's argument has a %, which matryer/is prints garbled \(%!C\(MISSING\)\): it uses the source text as a format string; assert on the value with an if that calls t\.Fatalf until matryer/is#63 ships$`
	c.True(len("a long argument, past forty characters: 50%") > 0) // want `^c\.True's argument has a %`
	c.True(strings.HasPrefix(s, "/a%2Fb")) // want `^c\.True on strings\.HasPrefix prints no value when it fails; use an if that calls t\.Fatalf with the values \(Go code review: useful test failures\); its % also prints garbled \(matryer/is#63\)$`
	c.True(strings.HasSuffix(s, "/a%2Fb")) // want `^c\.True on strings\.HasSuffix prints no value when it fails; use an if that calls t\.Fatalf with the values \(Go code review: useful test failures\); its % also prints garbled \(matryer/is#63\)$`

	// A named bool, a call with no compared value, a != against a constant
	// or nil (its failure shows the value), an || and a negated comparison
	// stay allowed.
	c.True(ok)
	c.True(strings.EqualFold(s, "X"))
	c.True(err != nil)
	c.True(got != 0)
	c.True(0 != got)
	c.True(s != "")
	c.True(got > want)
	c.True(ok || got == want)
	c.True(!(got == want))
	c.Equal(got, want)

	// is.Equal compares with reflect.DeepEqual: a pointer == is not
	// reported. The if advice for != and Contains keeps the comparison, so
	// any operand type is.
	p, q := &got, &want
	var ps []*int
	c.True(p == q)
	c.True(p != q)                  // want `^c\.True on a != comparison`
	c.True(slices.Contains(ps, p)) // want `^c\.True on slices\.Contains`
}
