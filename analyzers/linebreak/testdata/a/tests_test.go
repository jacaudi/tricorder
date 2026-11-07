package a

import "testing"

// Test files are checked too (D173).
func TestBroken(t *testing.T) {
	x, y := 1, 2
	if x > 0 && // want `if condition is broken across lines`
		y > 0 {
		t.Error("broken")
	}
}
