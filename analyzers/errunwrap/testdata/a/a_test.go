package a

import "testing"

// Test files are checked.
type fakeErr struct{ cause error } // want `error type fakeErr holds a cause in field cause but`

func (f fakeErr) Error() string { return "fake" }

func TestFake(t *testing.T) {
	if (fakeErr{}).Error() != "fake" {
		t.Fatal("fake")
	}
}
