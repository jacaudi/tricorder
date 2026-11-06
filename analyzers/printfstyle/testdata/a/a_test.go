package a

import "testing"

// Test files are checked.

func TestFailure(t *testing.T) {
	t.Fatalf("setup failed") // want `^t\.Fatalf has nothing to format; call t\.Fatal instead`
}
