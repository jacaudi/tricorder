package a

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testify's EqualError and ErrorContains, as functions and as *Assertions
// methods of assert and require; the report is at the call.
func TestTestify(t *testing.T) {
	err := errNotFound
	assert.EqualError(t, err, "not found")  // want `^error compared by its text;`
	assert.ErrorContains(t, err, "not")     // want `^error compared by its text;`
	require.EqualError(t, err, "not found") // want `^error compared by its text;`
	require.ErrorContains(t, err, "not")    // want `^error compared by its text;`
	a := assert.New(t)
	a.EqualError(err, "not found") // want `^error compared by its text;`
	a.ErrorContains(err, "not")    // want `^error compared by its text;`
	r := require.New(t)
	r.EqualError(err, "not found") // want `^error compared by its text;`
	r.ErrorContains(err, "not")    // want `^error compared by its text;`
	assert.NoError(t, nil)
	require.NoError(t, nil)
}
