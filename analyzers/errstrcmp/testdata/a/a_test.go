package a

import "testing"

// _test.go files are checked (D162).
func TestNotFound(t *testing.T) {
	err := errNotFound
	if err.Error() != "not found" { // want `^error compared by its text;`
		t.Errorf("err = %v", err)
	}
}
