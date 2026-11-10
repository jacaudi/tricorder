package a

import "testing"

// testHelper returns true if n is even; test files are read.
func testHelper(n int) bool { return n%2 == 0 } // want `^doc says "returns true if"; describe a bool result with "reports whether" \(Go doc comments: functions\)$`

// TestNote is a test.
// TODO: finish. // want `^note TODO: has no owner; write TODO\(owner\): \(Go doc comments: notes\)$`
func TestNote(t *testing.T) { _ = testHelper(1) }
