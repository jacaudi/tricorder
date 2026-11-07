package a

import (
	"strconv"
	"testing"
)

type tableRow struct {
	give    string
	want    int
	wantErr bool
}

// The setup shape is reported in a loop over a table whose body reads a want
// field of the row: the failure belongs to one entry.
func TestTableLiteralWant(t *testing.T) {
	for _, tt := range []tableRow{{give: "1", want: 2}} {
		n, err := strconv.Atoi(tt.give)
		if err != nil {
			t.Fatal(err) // want `t\.Fatal in a loop stops at the first failing case; use t\.Error and continue, or a t\.Run subtest \(Go test comments: keep going\)`
		}
		if got := double(n); got != tt.want {
			t.Errorf("double(%d) = %d, want %d", n, got, tt.want)
		}
	}
}

func TestTableVariableWantErr(t *testing.T) {
	tests := []tableRow{{give: "x", wantErr: true}}
	for _, tt := range tests {
		err := load()
		if err != nil {
			t.Fatalf("load: %v", err) // want `t\.Fatalf in a loop stops at the first failing case`
		}
		if tt.wantErr {
			t.Log("want an error")
		}
	}
}

func TestTablePointerRows(t *testing.T) {
	for _, tt := range []*tableRow{{give: "1", want: 2}} {
		if err := load(); err != nil {
			t.FailNow() // want `t\.FailNow in a loop stops at the first failing case`
		}
		_ = tt.want
	}
}

func TestTableMap(t *testing.T) {
	for name, tt := range map[string]tableRow{"one": {give: "1", want: 2}} {
		if err := load(); err != nil {
			t.Fatal(name, err) // want `t\.Fatal in a loop stops at the first failing case`
		}
		_ = tt.want
	}
}

// A loop nested in the table loop is in the table loop.
func TestTableNestedLoop(t *testing.T) {
	for _, tt := range []tableRow{{give: "1", want: 2}} {
		_ = tt.want
		for range 3 {
			if err := load(); err != nil {
				t.Fatal(err) // want `t\.Fatal in a loop stops at the first failing case`
			}
		}
	}
}

// A read inside a closure in the loop body is a read in the loop body.
func TestTableWantReadInClosure(t *testing.T) {
	for _, tt := range []tableRow{{give: "1", want: 2}} {
		if err := load(); err != nil {
			t.Fatal(err) // want `t\.Fatal in a loop stops at the first failing case`
		}
		t.Run(tt.give, func(t *testing.T) { _ = tt.want })
	}
}

// Without a want field read, the table loop keeps the setup exemption.
func TestTableNoWantRead(t *testing.T) {
	for _, tt := range []tableRow{{give: "1", want: 2}} {
		n, err := strconv.Atoi(tt.give)
		if err != nil {
			t.Fatal(err)
		}
		t.Log(n)
	}
}

func TestTableOtherFieldNames(t *testing.T) {
	tests := []struct {
		expected int
		unwanted bool
	}{{expected: 1}}
	for _, tt := range tests {
		if err := load(); err != nil {
			t.Fatal(err)
		}
		_, _ = tt.expected, tt.unwanted
	}
}

// A want field read outside the loop does not count.
func TestTableWantReadOutsideTheLoop(t *testing.T) {
	tests := []tableRow{{give: "1", want: 2}}
	_ = tests[0].want
	for _, tt := range tests {
		if err := load(); err != nil {
			t.Fatal(err)
		}
		_ = tt.give
	}
}

// A loop over cases() is not a resolvable table: no rule guesses.
func TestRangeNotATable(t *testing.T) {
	for _, tc := range cases() {
		if err := load(); err != nil {
			t.Fatal(err)
		}
		_ = tc.want
	}
}

// A row that is not a composite literal makes the table unresolvable.
func TestTableRowNotALiteral(t *testing.T) {
	for _, tt := range []tableRow{mkRow()} {
		if err := load(); err != nil {
			t.Fatal(err)
		}
		_ = tt.want
	}
}

func mkRow() tableRow { return tableRow{} }

// A setup-shaped Fatal before the loop is not in a loop.
func TestSetupBeforeTheTableLoop(t *testing.T) {
	if err := load(); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []tableRow{{give: "1", want: 2}} {
		_ = tt.want
	}
}

// In a t.Run subtest the Fatal is not in the loop, whatever the loop reads.
func TestTableSubtest(t *testing.T) {
	for _, tt := range []tableRow{{give: "1", want: 2}} {
		t.Run(tt.give, func(t *testing.T) {
			if err := load(); err != nil {
				t.Fatal(err)
			}
			_ = tt.want
		})
	}
}

// The other shapes in a want table loop are reported as before.
func TestTableNotTheSetupShape(t *testing.T) {
	for _, tt := range []tableRow{{give: "1", want: 2}} {
		if got := double(1); got != tt.want {
			t.Fatalf("got %d", got) // want `t\.Fatalf in a loop stops at the first failing case`
		}
	}
}

func (tableRow) wantsErr() bool { return false }

// Only a field of the row variable counts: a want field of another value of
// the row type does not.
func TestTableWantOfAnotherVariable(t *testing.T) {
	for _, tt := range []tableRow{{give: "1"}} {
		other := tableRow{}
		_ = other.want
		if err := load(); err != nil {
			t.Fatal(err)
		}
		_ = tt.give
	}
}

// A method of the row variable is not a field, whatever its name starts with.
func TestTableWantMethod(t *testing.T) {
	for _, tt := range []tableRow{{give: "1"}} {
		_ = tt.wantsErr()
		if err := load(); err != nil {
			t.Fatal(err)
		}
	}
}

// A range with only a key has no row variable to read a want field from.
func TestTableKeyOnlyRange(t *testing.T) {
	tests := []tableRow{{give: "1", want: 2}}
	for i := range tests {
		if err := load(); err != nil {
			t.Fatal(err)
		}
		_ = tests[i].want
	}
}

// A three-clause loop over a table is not a range over it.
func TestTableIndexedForLoop(t *testing.T) {
	tests := []tableRow{{give: "1", want: 2}}
	for i := 0; i < len(tests); i++ {
		if err := load(); err != nil {
			t.Fatal(err)
		}
		_ = tests[i].want
	}
}
