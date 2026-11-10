package a

import "strings"

// UP-85: an ungrouped var x = v inside a function.

func count() int {
	var n = 5 // want `^var n = 5 inside a function; use n := 5 \(Uber: local variable declarations\)$`
	return n
}

func inClosure() func() int {
	return func() int {
		var s = "abc" // want `^var s = "abc" inside a function; use s := "abc" \(Uber: local variable declarations\)$`
		return len(s)
	}
}

func inClause(k int) int {
	switch k {
	case 1:
		var m = map[string]int{} // want `^var m = map\[string\]int\{\} inside a function; use m := map\[string\]int\{\}`
		return len(m)
	}
	return 0
}

// A new call that fills nothing is a plain initializer.
func newAlone() *config {
	var c = new(config) // want `^var c = new\(config\) inside a function; use c := new\(config\)`
	return c
}

func long() string {
	var line = strings.Repeat("abcdefghij", 3) + strings.ToUpper("klmnopqrst") // want `^var line = … inside a function; use line := … \(Uber: local variable declarations\)$`
	return line
}

// Not reported.

var packageLevel = 5

func addressed() *int {
	var p = 30 // newval's domain
	return &p
}

func addressedInClosure() func() *int {
	var p = 30
	return func() *int { return &(p) }
}

func grouped() int {
	var (
		a = 1
		b = 2
	)
	var (
		c = 3
	)
	return a + b + c
}

func multiName() int {
	var a, b = 1, 2
	return a + b
}

func typedVar() int {
	var a int = 1
	return a
}

func noInit() int {
	var a int
	return a
}

func blank() {
	var _ = strings.ToUpper("x")
}

// An empty slice literal is left to revive enforce-slice-style, which asks
// for a nil slice (var s []int) on the same line.
func emptySlice() []int {
	var s = []int{}
	return s
}

// Each declaration gets one diagnostic: these are EG-D8's and UP-86's.
func otherClauses() (*[]int, point) {
	var s = new([]int) // want `^new\(\[\]int\) returns a pointer to a nil slice`
	var p = point{}    // want `^var p = point\{\} spells out the zero value`
	return s, p
}
