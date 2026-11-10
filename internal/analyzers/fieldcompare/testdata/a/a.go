package a

import (
	"bytes"
	"encoding/json"
)

type point struct{ X, Y, Z int }

// A file that is not a _test.go file is not checked (D173).
func same(a, b point) bool {
	return a.X == b.X && a.Y == b.Y && a.Z == b.Z
}

func sameJSON(a, b point) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return bytes.Equal(x, y)
}
