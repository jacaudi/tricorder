package a

import "testing"

// Test files are checked too (D173).
func TestLimit(t *testing.T) {
	x := 3
	if Limit == x { // want `constant Limit is on the left of the comparison`
		t.Error("at the limit")
	}
}
