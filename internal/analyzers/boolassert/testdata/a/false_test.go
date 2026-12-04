package a

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testify's False is checked as True of the negated argument: False(a == b)
// is True(a != b).
func TestFalse(t *testing.T) {
	got, want, s, n := 1, 2, "x", 5
	var n64 int64 = 5
	var xs []string
	var err error

	assert.False(t, got == want)                // want `^assert\.False on an == comparison prints no value when it fails; use assert\.NotEqual \(Go code review: useful test failures\)$`
	assert.False(t, got != want)                // want `^assert\.False on a != comparison prints no value when it fails; use assert\.Equal \(Go code review: useful test failures\)$`
	assert.False(t, n64 != 5)                   // want `^assert\.False on a != comparison prints no value when it fails; use assert\.Equal\(t, int64\(5\), n64\) \(Go code review`
	assert.False(t, strings.Contains(s, "y"))   // want `^assert\.False on strings\.Contains prints no value when it fails; use assert\.NotContains\(t, s, "y"\) \(Go code review`
	assert.False(t, !strings.Contains(s, "y"))  // want `^assert\.False on strings\.Contains prints no value when it fails; use assert\.Contains\(t, s, "y"\) \(Go code review`
	assert.False(t, slices.Contains(xs, "y"))   // want `^assert\.False on slices\.Contains prints no value when it fails; use assert\.NotContains\(t, xs, "y"\) \(Go code review`
	assert.False(t, strings.HasSuffix(s, "y"))  // want `^assert\.False on strings\.HasSuffix prints no value when it fails; pass assert\.False a message that prints the values \(Go code review`
	assert.False(t, !strings.HasSuffix(s, "y")) // want `^assert\.False on strings\.HasSuffix prints no value when it fails; pass assert\.False a message that prints the values \(Go code review`
	assert.False(t, strings.HasPrefix(s, "y"))  // want `^assert\.False on strings\.HasPrefix prints no value when it fails; pass assert\.False a message that prints the values \(Go code review`

	a := assert.New(t)
	a.False(got == want)               // want `^a\.False on an == comparison prints no value when it fails; use a\.NotEqual \(Go code review`
	a.False(n64 != 5)                  // want `^a\.False on a != comparison prints no value when it fails; use a\.Equal\(int64\(5\), n64\) \(Go code review`
	a.False(!strings.Contains(s, "y")) // want `^a\.False on strings\.Contains prints no value when it fails; use a\.Contains\(s, "y"\) \(Go code review`
	a.False(strings.HasSuffix(s, "y")) // want `^a\.False on strings\.HasSuffix prints no value when it fails; pass a\.False a message that prints the values \(Go code review`

	require.False(t, got == want)              // want `^require\.False on an == comparison prints no value when it fails; use require\.NotEqual \(Go code review`
	require.False(t, got != want)              // want `^require\.False on a != comparison prints no value when it fails; use require\.Equal \(Go code review`
	require.False(t, strings.Contains(s, "y")) // want `^require\.False on strings\.Contains prints no value when it fails; use require\.NotContains\(t, s, "y"\) \(Go code review`
	r := require.New(t)
	r.False(got != want)              // want `^r\.False on a != comparison prints no value when it fails; use r\.Equal \(Go code review`
	r.False(slices.Contains(xs, "y")) // want `^r\.False on slices\.Contains prints no value when it fails; use r\.NotContains\(xs, "y"\) \(Go code review`

	// A == against a constant or nil is a != under the negation: its
	// failure shows the value. && and || have no one-assertion form, a
	// pointer compares by identity, and a message may print the values. A
	// negated comparison and other comparisons stay allowed, as under True.
	p, q := &got, &want
	assert.False(t, !(got == want))
	assert.False(t, got < want)
	assert.False(t, n == 5)
	assert.False(t, err == nil)
	assert.False(t, got == want && s == "")
	assert.False(t, got == want || s == "")
	assert.False(t, p == q)
	assert.False(t, p != q)
	assert.False(t, got == want, "got %d, want %d", got, want)
	a.False(n == 5)
	r.False(got == want, "got %d", got)
}
