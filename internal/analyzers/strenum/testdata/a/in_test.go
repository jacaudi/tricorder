package a

import "testing"

// Test files are skipped, even for an exported function.
func Helper(kind string) bool {
	return kind == "a" || kind == "b"
}

func TestHelper(t *testing.T) {
	if !Helper("a") {
		t.Error("a")
	}
}
