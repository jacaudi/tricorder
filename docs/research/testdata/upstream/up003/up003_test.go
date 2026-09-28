package up003

import "testing"

func TestDo_thing(t *testing.T) { // UP-3 exemption: Test func with underscore must NOT be reported
	if Do_thing(1) != 2 {
		t.Fatal("want 2")
	}
}
