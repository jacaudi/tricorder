package a_test

import "testing"

// extHelper returns true if n is even; an external test package is read.
func extHelper(n int) bool { return n%2 == 0 } // want `^doc says "returns true if"; describe a bool result with "reports whether" \(Go doc comments: functions\)$`

func TestExt(t *testing.T) { _ = extHelper(1) }
