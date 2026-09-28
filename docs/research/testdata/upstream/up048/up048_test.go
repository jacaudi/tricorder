// Package up048 plants a panic in a test (UP-48).
package up048

import (
	"strconv"
	"testing"
)

func TestAtoi(t *testing.T) {
	n, err := strconv.Atoi("1")
	if err != nil {
		panic(err) // UP-48: panic instead of t.Fatal
	}
	if n != 1 {
		t.Errorf("Atoi(%q) = %d, want 1", "1", n)
	}
}
