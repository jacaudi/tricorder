package a

import "testing"

// A file that does not import assert or require is not checked.
func TestPlain(t *testing.T) {
	t.Error("x")
	t.Fatal("x")
}
