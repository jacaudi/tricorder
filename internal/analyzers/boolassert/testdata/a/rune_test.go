package a

import (
	"testing"

	"a/kinds"

	"github.com/stretchr/testify/assert"
)

const r = 'x'

// An untyped rune constant that is not a literal defaults to rune too, and
// a constant expression gets its operand's type written out.
func TestRuneConstants(t *testing.T) {
	n := 120
	assert.True(t, n == r)             // want `; use assert\.Equal\(t, int\(r\), n\) \(Go code review`
	assert.True(t, n == 'w'+1)         // want `; use assert\.Equal\(t, int\('w' \+ 1\), n\) \(Go code review`
	assert.True(t, n == kinds.Untyped) // want `; use assert\.Equal\(t, int\(kinds\.Untyped\), n\) \(Go code review`
	assert.True(t, n == -1)            // want `; use assert\.Equal\(t, -1, n\) \(Go code review`
}
