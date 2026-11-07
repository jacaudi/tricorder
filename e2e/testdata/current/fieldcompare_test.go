package fixture

import (
	"bytes"
	"encoding/json"
	"testing"
)

type fieldPoint struct{ X, Y, Z int }

func TestFieldCompare(t *testing.T) {
	got, want := fieldPoint{X: 1}, fieldPoint{X: 2}
	if got.X != want.X || got.Y != want.Y || got.Z != want.Z {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestFieldCompareJSON(t *testing.T) {
	got, _ := json.Marshal(fieldPoint{X: 1})
	want, _ := json.Marshal(fieldPoint{X: 2})
	if !bytes.Equal(got, want) {
		t.Errorf("got %s, want %s", got, want)
	}
}
