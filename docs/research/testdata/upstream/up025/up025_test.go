package up025

import (
	. "testing" // UP-25: dot import in a test file (C04 allows)
)

func TestUpper(t *T) {
	if Upper("a") != "A" {
		t.Fatal("want A")
	}
}
