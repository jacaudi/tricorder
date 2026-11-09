package c2_test

import (
	"testing"

	t2 "fixture/modalias/lib/tf"
)

func TestExternal(t *testing.T) {
	if t2.Name == "" {
		t.Fatal("no name")
	}
}
