package up117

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
	for _, tt := range tests {
		if got := double(tt.give); got != tt.want {
			t.Fatalf("double(%d) = %d, want %d", tt.give, got, tt.want) // UP-117: t.Fatal in a non-subtest loop
		}
	}
}
