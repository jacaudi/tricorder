package a

import "testing"

// A file that is not a _test.go file is not checked (D173).
func check(t *testing.T) {
	t.Errorf("expected %d", 1)
	t.Errorf("want %d, got %d", 1, 2)
}
