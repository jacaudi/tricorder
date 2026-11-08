package suffix

import (
	mathpkg "math"
	neturlpkg "net/url"
)

// OK keeps the pkg suffix, so it is not reported.
func OK() float64 {
	math, url := 1.0, "x"
	_ = url
	_, _ = neturlpkg.Parse("x")
	return mathpkg.Abs(math)
}
