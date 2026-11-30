package a

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/matryer/is"
	"github.com/stretchr/testify/assert"
)

type Kind string

const KindX Kind = "x"

// Equal and Contains take any, so an untyped constant arrives with its
// default type (int, string): the advice writes the conversion to the
// other operand's type, or Equal(t, 5, n64) would fail where n64 == 5 holds.
func TestConstantTypes(t *testing.T) {
	var n64 int64 = 5
	var f32 float32 = 0.5
	var d time.Duration
	k, got := Kind("x"), 5
	kinds, ns := []Kind{"a"}, []int64{1, 2}

	assert.True(t, n64 == 5)                    // want `; use assert\.Equal\(t, int64\(5\), n64\) \(Go code review`
	assert.True(t, 5 == n64)                    // want `; use assert\.Equal\(t, int64\(5\), n64\) \(Go code review`
	assert.True(t, f32 == 0.5)                  // want `; use assert\.Equal\(t, float32\(0\.5\), f32\) \(Go code review`
	assert.True(t, k == "x")                    // want `; use assert\.Equal\(t, Kind\("x"\), k\) \(Go code review`
	assert.True(t, d == 0)                      // want `; use assert\.Equal\(t, time\.Duration\(0\), d\) \(Go code review`
	assert.True(t, slices.Contains(kinds, "a")) // want `; use assert\.Contains\(t, kinds, Kind\("a"\)\) \(Go code review`
	assert.True(t, slices.Contains(ns, 2))      // want `; use assert\.Contains\(t, ns, int64\(2\)\) \(Go code review`
	assert.True(t, !slices.Contains(ns, 2))     // want `; use assert\.NotContains\(t, ns, int64\(2\)\) \(Go code review`

	// A constant of its default type, or a typed constant, needs no conversion.
	assert.True(t, got == 5)            // want `; use assert\.Equal\(t, 5, got\) \(Go code review`
	assert.True(t, k == KindX)          // want `; use assert\.Equal\(t, KindX, k\) \(Go code review`
	assert.True(t, n64 == math.MaxInt8) // want `; use assert\.Equal\(t, int64\(math\.MaxInt8\), n64\) \(Go code review`
	assert.True(t, d == time.Second)    // want `; use assert\.Equal\(t, time\.Second, d\) \(Go code review`
	assert.True(t, n64 == int64(5))     // want `; use assert\.Equal\(t, int64\(5\), n64\) \(Go code review`
	var r rune
	var b byte
	assert.True(t, r == 'a') // want `; use assert\.Equal\(t, 'a', r\) \(Go code review`
	assert.True(t, b == 'a') // want `; use assert\.Equal\(t, byte\('a'\), b\) \(Go code review`
	a := assert.New(t)
	a.True(n64 == 5) // want `; use a\.Equal\(int64\(5\), n64\) \(Go code review`

	c := is.New(t)
	c.True(n64 == 5) // want `; use c\.Equal\(n64, int64\(5\)\) \(Go code review`
	c.True(k == "x") // want `; use c\.Equal\(k, Kind\("x"\)\) \(Go code review`
}
