package a

import "testing"

// Only _test.go files are checked: a production helper may name a subtest
// anything.
func helper(t *testing.T) {
	t.Run("has a space", func(t *testing.T) {})
}
