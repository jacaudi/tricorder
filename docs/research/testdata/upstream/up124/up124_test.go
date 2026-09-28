package up124

import (
	"testing"

	"example.com/upstream/up124" // UP-124: same-package test imports the package under test
)

func TestDouble(t *testing.T) {
	if got := up124.Double(2); got != 4 {
		t.Errorf("Double(2) = %d, want 4", got)
	}
}
