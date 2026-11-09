package v1

import (
	"testing"

	p2 "fixture/modalias/lib/vari"
)

func TestName(t *testing.T) {
	if Name() == "" || p2.Name == "" {
		t.Fatal("no name")
	}
}
