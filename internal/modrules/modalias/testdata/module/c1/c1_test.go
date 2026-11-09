package c1

import (
	"testing"

	t1 "fixture/modalias/lib/tf"
)

func TestNames(t *testing.T) {
	if len(Names()) == 0 || t1.Name == "" {
		t.Fatal("no names")
	}
}
