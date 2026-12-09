package up025

import (
	. "testing" // UP-25: dot import in a test file, reported (C04)
)

func TestUpper(t *T) {
	if Upper("a") != "A" {
		t.Fatal("want A")
	}
}
