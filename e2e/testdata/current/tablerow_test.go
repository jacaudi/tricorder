package fixture

import "testing"

func TestTableRow(t *testing.T) {
	tests := []struct {
		give  int
		check func(int) bool
	}{
		{give: 1, check: func(n int) bool { return n == 1 }},
	}
	for i, tt := range tests {
		if !tt.check(tt.give) {
			t.Errorf("case %d: check failed", i)
		}
	}
}
