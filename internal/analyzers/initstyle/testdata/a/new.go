package a

import "encoding/json"

// EG-D8: new of a slice, map or chan type.

type names []string

func newSlice() *[]int {
	return new([]int) // want `^new\(\[\]int\) returns a pointer to a nil slice; use make\(\[\]int, …\), which returns the slice itself, not a pointer to it \(Effective Go: allocation with make\)$`
}

func newMap() *map[string]int {
	return new(map[string]int) // want `^new\(map\[string\]int\) returns a pointer to a nil map; use make\(map\[string\]int, …\), which returns the map itself, not a pointer to it \(Effective Go: allocation with make\)$`
}

func newChan() *<-chan int {
	return new(<-chan int) // want `^new\(<-chan int\) returns a pointer to a nil chan; use make\(<-chan int, …\), which returns the chan itself`
}

// A named type counts by its underlying type.
func newNamed() *names {
	return new(names) // want `^new\(names\) returns a pointer to a nil slice; use make\(names, …\)`
}

// Package-level expressions are checked too.
var global = new([]string) // want `^new\(\[\]string\) returns a pointer to a nil slice`

// A decode target (commit bf2c1f0): new of a map is reported; var m T with &m, the form
// newval accepts, is not.
func decodeNew(b []byte) error {
	return json.Unmarshal(b, new(map[string]any)) // want `^new\(map\[string\]any\) returns a pointer to a nil map; use make\(map\[string\]any, …\)`
}

func decodeVar(b []byte) error {
	var m map[string]any
	return json.Unmarshal(b, &m)
}

// Not reported: Go 1.26 new(expr) with a slice value, other types, and a type
// parameter, whose underlying type is its constraint interface.
func notReported() {
	_ = new([]int{1})
	_ = new(int)
	_ = new([2]int)
	_ = new(*[]int)
	_ = new(struct{ n int })
}

func generic[S ~[]int]() *S {
	return new(S)
}
