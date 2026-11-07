package a

import (
	"math"
	"net/http"
	"time"
)

// Limit is a package-level constant.
const Limit = 10

// Level is a named type.
type Level int

// Debug is a typed constant of a named type.
const Debug Level = 1

func packageConst(x int) bool {
	return Limit == x // want `constant Limit is on the left of the comparison; put the variable on the left \(Google style: conditionals and loops\)`
}

func notEqual(x int) bool {
	return Limit != x // want `constant Limit is on the left of the comparison; put the variable on the left`
}

func localConst(x int) bool {
	const maxLocal = 3
	return maxLocal == x // want `constant maxLocal is on the left of the comparison; put the variable on the left`
}

func importedConst(x int64, code int) (bool, bool) {
	return math.MaxInt64 == x, http.StatusOK == code // want `constant math.MaxInt64 is on the left of the comparison` `constant http.StatusOK is on the left of the comparison`
}

func importedNamedType(d time.Duration) bool {
	return time.Second == d // want `constant time.Second is on the left of the comparison`
}

func namedType(l Level) bool {
	return Debug == l // want `constant Debug is on the left of the comparison`
}

// The message prints the constant without its parentheses.
func parens(x int) (bool, bool) {
	return (Limit) == x, Limit == (x) // want `constant Limit is on the left of the comparison` `constant Limit is on the left of the comparison`
}

func inCondition(x int) {
	if Limit == x { // want `constant Limit is on the left of the comparison`
		return
	}
	for Limit != x { // want `constant Limit is on the left of the comparison`
		x++
	}
}

// A call or an index on the right is not constant.
func nonConstantRight(s []int) (bool, bool) {
	return Limit == len(s), Limit == s[0] // want `constant Limit is on the left of the comparison` `constant Limit is on the left of the comparison`
}

func twice(x, y int) bool {
	return Limit == x && // want `constant Limit is on the left of the comparison`
		Limit != y // want `constant Limit is on the left of the comparison`
}

func against(x any) bool {
	return Limit == x // want `constant Limit is on the left of the comparison`
}

// A constant that shadows true is an ordinary named constant.
func shadowedTrue(x int) bool {
	const true = 1
	return true == x // want `constant true is on the left of the comparison`
}
