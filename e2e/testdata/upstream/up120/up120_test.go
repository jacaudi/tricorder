package up120

import (
	"bytes"
	"encoding/json"
	"testing"
)

type point struct {
	X int `json:"x"`
	Y int `json:"y"`
	Z int `json:"z"`
}

func move(p point) point { return point{X: p.X + 1, Y: p.Y + 1} }

func TestMoveFields(t *testing.T) {
	got := move(point{X: 1, Y: 2})
	want := point{X: 2, Y: 3}
	if got.X != want.X || got.Y != want.Y || got.Z != want.Z { // UP-120: field-by-field comparison
		t.Errorf("move() = %v, want %v", got, want)
	}
}

func TestMoveJSON(t *testing.T) {
	gotJSON, err := json.Marshal(move(point{X: 0, Y: 0}))
	if err != nil {
		t.Fatal(err)
	}
	wantJSON, err := json.Marshal(point{X: 1, Y: 1})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotJSON, wantJSON) { // UP-120: compares serialized bytes
		t.Errorf("move() = %s, want %s", gotJSON, wantJSON)
	}
}
