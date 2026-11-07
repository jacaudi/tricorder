package up117

import (
	"strconv"
	"testing"
)

func TestDoubleParsed(t *testing.T) {
	tests := []struct {
		give string
		want int
	}{
		{give: "1", want: 2},
		{give: "2", want: 4},
	}
	for _, tt := range tests {
		n, err := strconv.Atoi(tt.give)
		if err != nil {
			t.Fatal(err) // UP-117: a setup-shaped Fatal for one table entry
		}
		if got := double(n); got != tt.want {
			t.Errorf("double(%d) = %d, want %d", n, got, tt.want)
		}
	}
}
