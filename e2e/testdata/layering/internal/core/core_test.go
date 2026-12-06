package core_test

import (
	"testing"

	"example.com/layering/internal/engine"
)

// A test file may import a layer above its package.
func TestNames(t *testing.T) {
	if got := engine.Names(); len(got) != 2 {
		t.Fatalf("Names() = %q, want 2 names", got)
	}
}
