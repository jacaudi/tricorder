package fixture

import "testing"

func TestFatalLoop(t *testing.T) {
	for _, n := range []int{1, 2} {
		if n < 0 {
			t.Fatal("negative")
		}
	}
}
