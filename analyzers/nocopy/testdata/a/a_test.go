package a

import (
	"strings"
	"testing"
)

// Test files are checked.
func TestBuild(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("x")
	c := sb // want `^sb copies a strings.Builder,`
	if c.Len() != 1 {
		t.Fatal("short")
	}
}
