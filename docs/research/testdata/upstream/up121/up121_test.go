package up121

import "testing"

func double(n int) int { return n * 2 }

func check(t *testing.T, give, want int) {
	t.Helper()
	if got := double(give); got != want {
		t.Errorf("double(%d) = %d, want %d", give, got, want)
	}
}

func TestDouble(t *testing.T) {
	t.Run("two becomes four", func(t *testing.T) { check(t, 2, 4) }) // UP-121: spaces in subtest name
	t.Run("in/out", func(t *testing.T) { check(t, 3, 6) })           // UP-121: slash in subtest name
	t.Run("tab\tname", func(t *testing.T) { check(t, 4, 8) })        // UP-121: non-printing character in subtest name
}
