package a

import (
	"strings"
	"testing"
)

// Test files are checked too (D173).
func TestParam(t *testing.T) {
	check := func(s []string) {
		if s == nil { // want `tests slice emptiness with s == nil; use len\(s\) == 0`
			t.Error("nil")
		}
	}
	check(nil)
}

func TestFromCall(t *testing.T) {
	parts := strings.Split("a", ",")
	if parts == nil {
		t.Error("nil")
	}
}
