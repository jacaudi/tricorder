package a

import (
	"slices"
	"testing"

	k2 "a/kinds"

	"github.com/stretchr/testify/assert"
)

// The conversion names the type as this file can: through the import's
// alias. A type the file cannot name, unexported or of a package it does not
// import, gets the advice without the whole call.
func TestQualifiedTypes(t *testing.T) {
	var kk k2.Kind = "a"
	assert.True(t, kk == "a")                        // want `; use assert\.Equal\(t, k2\.Kind\("a"\), kk\) \(Go code review`
	assert.True(t, k2.Get().Level == 2)              // want `; use assert\.Equal with the constant converted to the operand's type \(Go code review`
	assert.True(t, k2.Small() == 1)                  // want `; use assert\.Equal with the constant converted to the operand's type \(Go code review`
	assert.True(t, k2.Timeout() == 5)                // want `; use assert\.Equal with the constant converted to the operand's type \(Go code review`
	assert.True(t, slices.Contains(k2.Levels(), 2))  // want `; use assert\.Contains with the constant converted to the slice's element type \(Go code review`
	assert.True(t, !slices.Contains(k2.Levels(), 2)) // want `; use assert\.NotContains with the constant converted to the slice's element type \(Go code review`
}
