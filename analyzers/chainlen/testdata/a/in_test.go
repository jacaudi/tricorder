package a

import "testing"

// Test files are not read.
func TestLong(t *testing.T) {
	_ = New().A().A().A().A().A().A().A().A()
}
