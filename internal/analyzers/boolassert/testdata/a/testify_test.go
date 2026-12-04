package a

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTestify(t *testing.T) {
	got, want, s := 1, 2, "x"
	var xs []string

	assert.True(t, got == want)               // want `^assert\.True on an == comparison prints no value when it fails; use assert\.Equal \(Go code review: useful test failures\)$`
	require.True(t, got != want)              // want `^require\.True on a != comparison prints no value when it fails; use require\.NotEqual`
	assert.True(t, strings.Contains(s, "y"))  // want `^assert\.True on strings\.Contains prints no value when it fails; use assert\.Contains`
	assert.True(t, !strings.Contains(s, "y")) // want `^assert\.True on strings\.Contains prints no value when it fails; use assert\.NotContains`
	assert.True(t, slices.Contains(xs, "y"))  // want `^assert\.True on slices\.Contains prints no value when it fails; use assert\.Contains`
	assert.True(t, strings.HasPrefix(s, "y")) // want `^assert\.True on strings\.HasPrefix prints no value when it fails; pass assert\.True a message that prints the values`
	assert.True(t, strings.HasSuffix(s, "y"))  // want `^assert\.True on strings\.HasSuffix prints no value when it fails; pass assert\.True a message that prints the values \(Go code review`
	assert.True(t, !strings.HasSuffix(s, "y")) // want `^assert\.True on strings\.HasSuffix prints no value when it fails; pass assert\.True a message that prints the values \(Go code review`
	assert.True(t, got == want && s == "")    // want `^assert\.True on an && condition prints no value when it fails; use one require assertion per condition, which stops at the first failure, or nest the later ones in if assert\.True\(t, got == want\) \{ … \}: assert does not stop, so a later condition that relies on an earlier one would run anyway \(Go code review: useful test failures\)$`
	require.True(t, got == want && s == "")   // want `^require\.True on an && condition prints no value when it fails; use one assertion per condition \(Go code review: useful test failures\)$`

	// The guard pattern: split under assert, the second condition would
	// call err.Error() on a nil err and panic.
	var err error
	assert.True(t, err != nil && strings.Contains(err.Error(), "boom")) // want `use one require assertion per condition, which stops at the first failure, or nest the later ones in if assert\.True\(t, err != nil\) \{ … \}`

	assert.True(t, err != nil && got == want && s == "") // want `nest the later ones in if assert\.True\(t, err != nil\) \{ … \}`

	a := assert.New(t)
	a.True(err != nil && strings.Contains(err.Error(), "boom")) // want `nest the later ones in if a\.True\(err != nil\) \{ … \}`
	a.True(got == want) // want `^a\.True on an == comparison prints no value when it fails; use a\.Equal`
	r := require.New(t)
	r.True(strings.Contains(s, "y")) // want `^r\.True on strings\.Contains prints no value when it fails; use r\.Contains`

	// A message that prints the values, testify's own % handling, and a
	// named bool stay allowed.
	assert.True(t, strings.HasPrefix(s, "y"), "%q lacks the prefix", s)
	a.True(got == want, "got %d, want %d", got, want)
	assert.True(t, len("50%") > 0)
	assert.True(t, got > want)

	// Equal and Contains compare with reflect.DeepEqual, so for operands
	// other than numbers, strings and bools the advice would turn an
	// identity check into a deep one: not reported.
	p, q := &got, &want
	var ps []*int
	var e1, e2 error
	assert.True(t, p == q)
	assert.True(t, p != q)
	assert.True(t, e1 == e2)
	assert.True(t, slices.Contains(ps, p))
	assert.True(t, !slices.Contains(ps, p))
}

func _(t *testing.T) {
	assert.True(t, 1+1 == len("ab")) // want `^assert\.True on an == comparison`
}
