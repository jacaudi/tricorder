package a

import "testing"

// Test files are checked.
func TestPlaceholder(t *testing.T) {
	got := 1
	_ = got // want `^_ = got is a placeholder`
}
