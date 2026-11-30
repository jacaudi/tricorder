package a

import "github.com/matryer/is"

// Check is not a test file: boolassert checks _test.go files only.
func Check(c *is.I, got, want int) { c.True(got == want) }
