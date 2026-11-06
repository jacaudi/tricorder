package a

import "testing"

// Test files are checked.

func TestLog(t *testing.T) {
	var s ptrS
	t.Log(s) // want `^s is a ptrS value, but String is declared on \*ptrS, so t\.Log prints it without calling String; pass &s`
}
