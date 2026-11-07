package a

import (
	"errors"
	"testing"

	"a/ext"
)

func parse(s string) (int, error) {
	if s == "" {
		return 0, errors.New("empty")
	}
	return len(s), nil
}

func TestNamedRowType(t *testing.T) {
	type fieldRow struct {
		name  string
		give  string
		check func(t *testing.T, got int) // want `table field check is a function the loop calls; put the logic in the loop or write separate tests \(Uber: test tables\)`
	}
	tests := []fieldRow{
		{name: "one", give: "x", check: func(t *testing.T, got int) {}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _ := parse(tt.give)
			tt.check(t, got)
		})
	}
}

func TestAnonymousRowType(t *testing.T) {
	tests := []struct {
		give  string
		check func(int) // want `table field check is a function the loop calls;`
	}{
		{give: "x", check: func(int) {}},
	}
	for _, tt := range tests {
		got, _ := parse(tt.give)
		tt.check(got)
	}
}

func TestCalledTwiceReportedOnce(t *testing.T) {
	tests := []struct {
		give  string
		check func(int) // want `table field check is a function the loop calls;`
	}{
		{give: "x", check: func(int) {}},
	}
	for _, tt := range tests {
		got, _ := parse(tt.give)
		tt.check(got)
		tt.check(got + 1)
	}
}

type validator func(int) error

func TestNamedFuncType(t *testing.T) {
	tests := []struct {
		give  string
		valid validator // want `table field valid is a function the loop calls;`
	}{
		{give: "x", valid: func(int) error { return nil }},
	}
	for _, tt := range tests {
		got, _ := parse(tt.give)
		if err := tt.valid(got); err != nil {
			t.Error(err)
		}
	}
}

func TestTwoFields(t *testing.T) {
	tests := []struct {
		give  string
		setup func() // want `table field setup is a function the loop calls;`
		check func() // want `table field check is a function the loop calls;`
		idle  func()
	}{
		{give: "x"},
	}
	for _, tt := range tests {
		tt.setup()
		tt.check()
	}
}

func TestFieldMapTable(t *testing.T) {
	tests := map[string]struct {
		check func() // want `table field check is a function the loop calls;`
	}{
		"one": {check: func() {}},
	}
	for _, tt := range tests {
		tt.check()
	}
}

func TestFieldPointerRows(t *testing.T) {
	for _, tt := range []*struct {
		check func() // want `table field check is a function the loop calls;`
	}{
		{check: func() {}},
	} {
		tt.check()
	}
}

func TestSharedRowTypeReportedOnce(t *testing.T) {
	type shared struct {
		check func() // want `table field check is a function the loop calls;`
	}
	first := []shared{{check: func() {}}}
	second := []shared{{check: func() {}}}
	for _, tt := range first {
		tt.check()
	}
	for _, tt := range second {
		tt.check()
	}
}

func TestFieldNeverCalled(t *testing.T) {
	tests := []struct {
		give  string
		check func(int)
	}{
		{give: "x", check: func(int) {}},
	}
	for _, tt := range tests {
		got, _ := parse(tt.give)
		_ = got
	}
}

func run(f func(int)) { f(0) }

func TestFieldPassedNotCalled(t *testing.T) {
	tests := []struct {
		check func(int)
	}{
		{check: func(int) {}},
	}
	for _, tt := range tests {
		run(tt.check)
	}
}

func TestBranchingBoolsNotReported(t *testing.T) {
	tests := []struct {
		give     string
		wantErr  bool
		wantZero bool
	}{
		{give: "", wantErr: true},
		{give: "x", wantZero: false},
	}
	for _, tt := range tests {
		got, err := parse(tt.give)
		if tt.wantErr {
			if err == nil {
				t.Error("want error")
			}
			continue
		}
		if tt.wantZero && got != 0 {
			t.Error("want zero")
		}
	}
}

func TestOtherVariableCall(t *testing.T) {
	other := struct{ check func() }{check: func() {}}
	tests := []struct {
		give  string
		check func()
	}{
		{give: "x"},
	}
	for _, tt := range tests {
		_ = tt.give
		other.check()
	}
}

func TestRowTypeFromAnotherPackage(t *testing.T) {
	tests := []ext.Row{
		{Name: "one", Check: func() error { return nil }},
	}
	for _, tt := range tests {
		if err := tt.Check(); err != nil {
			t.Error(err)
		}
	}
}

func TestRowTypeFromAnotherFile(t *testing.T) {
	tests := []otherFileRow{
		{check: func() {}},
	}
	for _, tt := range tests {
		tt.check()
	}
}

func TestRowsNotAllLiterals(t *testing.T) {
	mk := func() struct{ check func() } { return struct{ check func() }{} }
	for _, tt := range []struct{ check func() }{mk()} {
		tt.check()
	}
}
