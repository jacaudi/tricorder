package a

import (
	"fmt"
	"strconv"
	"testing"
)

type row struct {
	give int
	want int
}

func double(n int) int { return n * 2 }

func helper(n int) {}

func TestSliceVariable(t *testing.T) {
	tests := []row{{give: 1, want: 2}, {give: 2, want: 4}}
	for i, tt := range tests { // want `table row is identified by its index i; print the inputs or name the row instead \(Go test comments: identify the input\)`
		if got := double(tt.give); got != tt.want {
			t.Errorf("case %d: double() = %d, want %d", i, got, tt.want)
		}
	}
}

func TestRangeLiteral(t *testing.T) {
	for idx, tt := range []row{{give: 1, want: 2}} { // want `table row is identified by its index idx;`
		t.Log("case", idx, tt.give)
	}
}

func TestArrayTable(t *testing.T) {
	tests := [...]row{{give: 1, want: 2}}
	for i, tt := range tests { // want `table row is identified by its index i;`
		if double(tt.give) != tt.want {
			t.Fatalf("case %d", i)
		}
	}
}

func TestPointerRows(t *testing.T) {
	for i, tt := range []*row{{give: 1, want: 2}} { // want `table row is identified by its index i;`
		t.Skipf("case %d: %v", i, tt)
	}
}

func TestSubtestName(t *testing.T) {
	tests := []row{{give: 1, want: 2}}
	for i, tt := range tests { // want `table row is identified by its index i;`
		t.Run(fmt.Sprintf("case %d", i), func(t *testing.T) { _ = tt })
	}
}

func TestSubtestNameConverted(t *testing.T) {
	tests := []row{{give: 1, want: 2}}
	for i := range tests { // want `table row is identified by its index i;`
		t.Run(strconv.Itoa(i), func(t *testing.T) {})
	}
}

func TestInsideSubtest(t *testing.T) {
	tests := []row{{give: 1, want: 2}}
	for i, tt := range tests { // want `table row is identified by its index i;`
		t.Run("sub", func(t *testing.T) {
			if double(tt.give) != tt.want {
				t.Errorf("case %d", i)
			}
		})
	}
}

func BenchmarkRows(b *testing.B) {
	tests := []row{{give: 1, want: 2}}
	for i := range tests { // want `table row is identified by its index i;`
		b.Run(strconv.Itoa(i), func(b *testing.B) {})
	}
}

func check(tb testing.TB) {
	tests := []row{{give: 1, want: 2}}
	for i := range tests { // want `table row is identified by its index i;`
		tb.Errorf("case %d", i)
	}
}

func TestTwoMessages(t *testing.T) {
	tests := []row{{give: 1, want: 2}}
	for i := range tests { // want `table row is identified by its index i;`
		t.Errorf("case %d", i)
		t.Logf("case %d", i)
	}
}

func TestMapTable(t *testing.T) {
	tests := map[string]row{"one": {give: 1, want: 2}}
	for name, tt := range tests {
		if double(tt.give) != tt.want {
			t.Errorf("%s: wrong", name)
		}
	}
}

func TestIndexUsed(t *testing.T) {
	tests := []row{{give: 1, want: 2}}
	for i := range tests {
		if got := double(tests[i].give); got != tests[i].want {
			t.Errorf("case %d: got %d", i, got)
		}
	}
}

func TestIndexAlsoComputed(t *testing.T) {
	tests := []row{{give: 1, want: 2}}
	for i, tt := range tests {
		n := i * 2
		if double(tt.give) != tt.want+n {
			t.Errorf("case %d", i)
		}
	}
}

func TestIndexAlsoPassed(t *testing.T) {
	tests := []row{{give: 1, want: 2}}
	for i, tt := range tests {
		helper(i)
		t.Errorf("case %d: %v", i, tt)
	}
}

func TestIndexInRunBody(t *testing.T) {
	tests := []row{{give: 1, want: 2}}
	for i, tt := range tests {
		t.Run("sub", func(t *testing.T) {
			helper(i)
			_ = tt
		})
	}
}

func TestNoKey(t *testing.T) {
	tests := []row{{give: 1, want: 2}}
	for _, tt := range tests {
		if double(tt.give) != tt.want {
			t.Errorf("double(%d) wrong", tt.give)
		}
	}
}

func TestNoUses(t *testing.T) {
	tests := []row{{give: 1, want: 2}}
	for range tests {
		t.Error("wrong")
	}
}

type logger struct{}

func (logger) Errorf(format string, args ...any) {}

func TestOtherReceiver(t *testing.T) {
	tests := []row{{give: 1, want: 2}}
	var l logger
	for i := range tests {
		l.Errorf("case %d", i)
	}
}

func TestRowsNotStructs(t *testing.T) {
	for i, n := range []int{1, 2} {
		t.Errorf("case %d: %d", i, n)
	}
}

func rows() []row { return nil }

func TestRowsFromCall(t *testing.T) {
	for i := range rows() {
		t.Errorf("case %d", i)
	}
}

func FuzzRows(f *testing.F) {
	tests := []row{{give: 1, want: 2}}
	for i := range tests {
		f.Fatalf("case %d", i)
	}
}

// A table in a package-level function literal is read like one in a function
// declaration: the literal's body declares the variable the table is held in.
var _ = func(t *testing.T) {
	tests := []row{{give: 1, want: 2}}
	for i, tt := range tests { // want `table row is identified by its index i;`
		if got := double(tt.give); got != tt.want {
			t.Errorf("case %d: double() = %d, want %d", i, got, tt.want)
		}
	}
}
