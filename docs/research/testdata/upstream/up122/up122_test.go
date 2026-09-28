package up122

import "testing"

func double(n int) int { return n * 2 }

func TestDouble(t *testing.T) {
	cases := []struct { // UP-122: table not named tests
		name     string
		input    int // UP-122: input field not give
		expected int // UP-122: output field not want
	}{
		{name: "one", input: 1, expected: 2},
		{name: "two", input: 2, expected: 4},
	}
	for _, c := range cases { // UP-122: case variable not tt
		t.Run(c.name, func(t *testing.T) {
			if got := double(c.input); got != c.expected {
				t.Errorf("double(%d) = %d, want %d", c.input, got, c.expected)
			}
		})
	}
}
