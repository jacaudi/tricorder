package a

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testify's EqualError and ErrorContains and their …f forms, as functions and
// as *Assertions methods of assert and require; the report is at the call.
func TestTestify(t *testing.T) {
	err := errNotFound
	assert.EqualError(t, err, "not found")                 // want `^error compared by its text;`
	assert.ErrorContains(t, err, "not")                    // want `^error compared by its text;`
	require.EqualError(t, err, "not found")                // want `^error compared by its text;`
	require.ErrorContains(t, err, "not")                   // want `^error compared by its text;`
	assert.EqualErrorf(t, err, "not found", "case %d", 1)  // want `^error compared by its text;`
	assert.ErrorContainsf(t, err, "not", "case %d", 1)     // want `^error compared by its text;`
	require.EqualErrorf(t, err, "not found", "case %d", 1) // want `^error compared by its text;`
	require.ErrorContainsf(t, err, "not", "case %d", 1)    // want `^error compared by its text;`
	a := assert.New(t)
	a.EqualError(err, "not found")                // want `^error compared by its text;`
	a.ErrorContains(err, "not")                   // want `^error compared by its text;`
	a.EqualErrorf(err, "not found", "case %d", 1) // want `^error compared by its text;`
	a.ErrorContainsf(err, "not", "case %d", 1)    // want `^error compared by its text;`
	r := require.New(t)
	r.EqualError(err, "not found")                // want `^error compared by its text;`
	r.ErrorContains(err, "not")                   // want `^error compared by its text;`
	r.EqualErrorf(err, "not found", "case %d", 1) // want `^error compared by its text;`
	r.ErrorContainsf(err, "not", "case %d", 1)    // want `^error compared by its text;`
	assert.NoError(t, nil)
	require.NoError(t, nil)
}

// testify's Contains family with an error's text as the container and its
// Equal family with it as either value, as functions and as *Assertions
// methods; the report is at the Error() call.
func TestTestifyValues(t *testing.T) {
	err := errNotFound
	assert.Contains(t, err.Error(), "not")                    // want `^error compared by its text;`
	assert.NotContains(t, err.Error(), "not")                 // want `^error compared by its text;`
	assert.NotContainsf(t, err.Error(), "not", "case %d", 1)  // want `^error compared by its text;`
	assert.Containsf(t, err.Error(), "not", "case %d", 1)     // want `^error compared by its text;`
	assert.Equal(t, err.Error(), "not found")                 // want `^error compared by its text;`
	assert.Equal(t, "not found", err.Error())                 // want `^error compared by its text;`
	assert.NotEqual(t, "not found", err.Error())              // want `^error compared by its text;`
	assert.Equalf(t, "not found", err.Error(), "case %d", 1)  // want `^error compared by its text;`
	require.Contains(t, err.Error(), "not")                   // want `^error compared by its text;`
	require.NotContains(t, err.Error(), "not")                // want `^error compared by its text;`
	require.Containsf(t, err.Error(), "not", "case %d", 1)    // want `^error compared by its text;`
	require.Equal(t, err.Error(), "not found")                // want `^error compared by its text;`
	require.Equal(t, "not found", err.Error())                // want `^error compared by its text;`
	require.NotEqual(t, "not found", err.Error())             // want `^error compared by its text;`
	require.Equalf(t, "not found", err.Error(), "case %d", 1) // want `^error compared by its text;`
	a := assert.New(t)
	a.Contains(err.Error(), "not")                   // want `^error compared by its text;`
	a.NotContains(err.Error(), "not")                // want `^error compared by its text;`
	a.Containsf(err.Error(), "not", "case %d", 1)    // want `^error compared by its text;`
	a.Equal(err.Error(), "not found")                // want `^error compared by its text;`
	a.Equal("not found", err.Error())                // want `^error compared by its text;`
	a.NotEqual("not found", err.Error())             // want `^error compared by its text;`
	a.Equalf("not found", err.Error(), "case %d", 1) // want `^error compared by its text;`
	r := require.New(t)
	r.Contains(err.Error(), "not")                      // want `^error compared by its text;`
	r.NotContains(err.Error(), "not")                   // want `^error compared by its text;`
	r.Containsf(err.Error(), "not", "case %d", 1)       // want `^error compared by its text;`
	r.Equal(err.Error(), "not found")                   // want `^error compared by its text;`
	r.Equal("not found", err.Error())                   // want `^error compared by its text;`
	r.NotEqual("not found", err.Error())                // want `^error compared by its text;`
	r.NotEqualf("not found", err.Error(), "case %d", 1) // want `^error compared by its text;`
	r.Equalf("not found", err.Error(), "case %d", 1)    // want `^error compared by its text;`
}

// An error's text through a strings fold or a := variable is the same text.
func TestTestifyValuesFolded(t *testing.T) {
	err := errNotFound
	assert.Contains(t, strings.ToLower(err.Error()), "not")       // want `^error compared by its text;`
	require.Equal(t, "not found", strings.TrimSpace(err.Error())) // want `^error compared by its text;`
	msg := err.Error()                                            // want `^error compared by its text;`
	assert.Contains(t, msg, "not")
	require.Equal(t, "not found", msg)
}

// The Contains needle is not checked, two plain strings are not an error's
// text, another package's Contains is not testify's, and one multi-value
// argument is not an Error() call.
func TestTestifyValuesNegative(t *testing.T) {
	err := errNotFound
	assert.Contains(t, "msg", err.Error())
	require.Contains(t, "msg", err.Error())
	assert.New(t).Contains("msg", err.Error())
	assert.Equal(t, "a", "b")
	require.NotEqual(t, "a", "b")
	Contains(err.Error(), "not")
	assert.Equal(argsOf(t, err))
	assert.New(t).Equal(texts(err, err))
}

func argsOf(t *testing.T, err error) (*testing.T, string, string) { return t, err.Error(), "" }

// Contains is not testify's.
func Contains(s, contains string) bool { return false }
