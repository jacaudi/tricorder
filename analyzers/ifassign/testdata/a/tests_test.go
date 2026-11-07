package a

import (
	"os"
	"testing"
)

// Test files are checked too (D173).
func TestAssigns(t *testing.T) {
	var s string
	if len(os.Args) > 1 { // want `assigns s in both branches`
		s = "a"
	} else {
		s = "b"
	}
	_ = s
	err := os.Remove("x") // want `err is used only by the next if; declare it in the if statement`
	if err != nil {
		t.Fatal(err)
	}
}
