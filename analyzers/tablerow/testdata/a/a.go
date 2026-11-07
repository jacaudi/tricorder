package a

import "testing"

type prodRow struct {
	give  int
	check func(t *testing.T)
}

// Only _test.go files are checked: a production helper may index its rows or
// call their functions.
func helperTable(t *testing.T) {
	tests := []prodRow{{give: 1}}
	for i, tt := range tests {
		tt.check(t)
		t.Errorf("case %d", i)
	}
}
