package a

import "testing"

type row struct {
	name string
	want int
}

func TestSliceTable(t *testing.T) {
	tests := []row{
		{name: "has space", want: 1}, // want `subtest name "has space" contains a space;`
		{"in/out", 2},                // want `subtest name "in/out" contains a slash;`
		{name: "tab\tname"},          // want `subtest name "tab\\tname" contains a non-printing character;`
		{name: "fine_name", want: 3},
		{name: name()},
		{want: 4},
		{name: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { _ = tt.want })
	}
}

func TestRangeLiteral(t *testing.T) {
	for _, tt := range []struct{ name string }{
		{name: "in range"}, // want `subtest name "in range" contains a space;`
		{name: "ok"},
	} {
		t.Run(tt.name, func(t *testing.T) {})
	}
}

func TestPointerRows(t *testing.T) {
	for _, tt := range []*row{
		{name: "elided pointer"},       // want `subtest name "elided pointer" contains a space;`
		&row{name: "explicit pointer"}, // want `subtest name "explicit pointer" contains a space;`
	} {
		t.Run(tt.name, func(t *testing.T) {})
	}
}

func TestTwoRunsOneDiagnostic(t *testing.T) {
	for _, tt := range []row{
		{name: "used twice"}, // want `subtest name "used twice" contains a space;`
	} {
		t.Run(tt.name, func(t *testing.T) {})
		t.Run(tt.name, func(t *testing.T) {})
	}
}

func TestNestedInSubtest(t *testing.T) {
	tests := []row{
		{name: "outer table"}, // want `subtest name "outer table" contains a space;`
	}
	t.Run("outer", func(t *testing.T) {
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {})
		}
	})
}

func TestMapTable(t *testing.T) {
	for name, tt := range map[string]row{
		"key with space": {want: 1}, // want `subtest name "key with space" contains a space;`
		"in/out":         {want: 2}, // want `subtest name "in/out" contains a slash;`
		"fine_key":       {want: 3},
	} {
		t.Run(name, func(t *testing.T) { _ = tt.want })
	}
}

func TestMapTableFieldAndKey(t *testing.T) {
	for name, tt := range map[string]row{
		"key two": {name: "field two"}, // want `subtest name "key two" contains a space;` `subtest name "field two" contains a space;`
	} {
		t.Run(name, func(t *testing.T) {})
		t.Run(tt.name, func(t *testing.T) {})
	}
}

func TestSliceTableKeyIsNotAName(t *testing.T) {
	for i, tt := range []row{{name: "has space"}} {
		t.Run(string(rune('a'+i)), func(t *testing.T) {})
		_ = tt
	}
}

func TestUnresolvedTables(t *testing.T) {
	reassigned := []row{{name: "has space"}}
	reassigned = append(reassigned, row{name: "x y"})
	for _, tt := range reassigned {
		t.Run(tt.name, func(t *testing.T) {})
	}
	for _, tt := range []row{{name: "call row"}, tableRow()} {
		t.Run(tt.name, func(t *testing.T) {})
	}
	for _, tt := range tableRows() {
		t.Run(tt.name, func(t *testing.T) {})
	}
}

func tableRow() row { return row{} }

func tableRows() []row { return nil }

func TestArrayTable(t *testing.T) {
	tests := [...]row{
		{name: "array space"}, // want `subtest name "array space" contains a space;`
		{name: "array_ok"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {})
	}
}

func dynamicKey() string { return "dynamic key" }

func TestMapTableNonConstantKeys(t *testing.T) {
	for name := range map[string]row{
		dynamicKey():  {want: 1},
		"const space": {want: 2}, // want `subtest name "const space" contains a space;`
	} {
		t.Run(name, func(t *testing.T) {})
	}
}

func TestCopiedRowVariableIsNotResolved(t *testing.T) {
	for _, tt := range []row{{name: "copied row"}} {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {})
	}
}
