package a

import "testing"

// Test files are checked.
func helper(t *testing.T, ctx Context) {} // want `parameter ctx has the custom context type Context;`
