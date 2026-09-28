package up115

import "testing"

func double(n int) int { return n * 2 }

func TestDoubleOrder(t *testing.T) {
	const want = 4
	if got := double(2); got != want {
		t.Errorf("double(2): want %d, got %d", want, got) // UP-115: want before got
	}
}

func TestDoubleWords(t *testing.T) {
	const want = 6
	if got := double(3); got != want {
		t.Errorf("double(3) = %d, expected %d", got, want) // UP-115: expected/actual wording
	}
}

func TestDoubleName(t *testing.T) {
	const want = 8
	if got := double(4); got != want {
		t.Errorf("got %d, want %d", got, want) // UP-115: function not named
	}
}
