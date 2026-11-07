package a

import "testing"

// Test files are checked too (D173).
func helper(t *testing.T) (node *Node) { // want `result node repeats its type \*Node; rename it`
	t.Helper()
	return
}
