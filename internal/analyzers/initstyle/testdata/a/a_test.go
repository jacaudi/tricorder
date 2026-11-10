package a

import "testing"

// Test files are checked.
func TestOrigin(t *testing.T) {
	p := point{} // want `^p := point\{\} spells out the zero value`
	if p != origin() {
		t.Fatal("not the origin")
	}
}
