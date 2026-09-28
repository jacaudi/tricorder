package up118

import "testing"

func double(n int) int { return n * 2 }

func checkDouble(tb testing.TB, give, want int) { // UP-118: helper without tb.Helper()
	if got := double(give); got != want {
		tb.Errorf("double(%d) = %d, want %d", give, got, want)
	}
}

func TestDouble(t *testing.T) {
	checkDouble(t, 1, 2)
	checkDouble(t, 2, 4)
}
