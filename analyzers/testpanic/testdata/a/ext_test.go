package a_test

import "testing"

func TestExternal(t *testing.T) {
	panic("external test package") // want `panic in a test`
}
