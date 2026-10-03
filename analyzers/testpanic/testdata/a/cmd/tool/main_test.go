package main

import "testing"

// A main package's tests are tests like any other.
func TestTool(t *testing.T) {
	panic("package main test") // want `panic in a test`
}
