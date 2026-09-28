package up116

import "testing"

func double(n int) int { return n * 2 }

func TestDouble(t *testing.T) {
	tests := []struct {
		give int
		want int
	}{
		{give: 1, want: 2},
		{give: 2, want: 4},
	}
	for i, tt := range tests {
		if got := double(tt.give); got != tt.want {
			t.Errorf("case %d: double() = %d, want %d", i, got, tt.want) // UP-116: row identified by index
		}
	}
}
