package fix

import "testing"

const spaced = "named constant"

func TestLiterals(t *testing.T) {
	t.Run("two words", func(t *testing.T) {})      // want `^subtest name "two words" contains a space;`
	t.Run(`raw  name`, func(t *testing.T) {})      // want `^subtest name "raw  name" contains a space;`
	t.Run("say \"hi\" now", func(t *testing.T) {}) // want `^subtest name "say \\"hi\\" now" contains a space;`
}

// TestNoFix holds names the fix leaves alone: a slash or a non-printing
// character beside the space, a space written as an escape, a named constant.
func TestNoFix(t *testing.T) {
	t.Run("a b/c", func(t *testing.T) {})    // want `^subtest name "a b/c" contains a space;`
	t.Run("a b\tc", func(t *testing.T) {})   // want `^subtest name "a b\\tc" contains a space;`
	t.Run("a\x20b c", func(t *testing.T) {}) // want `^subtest name "a b c" contains a space;`
	t.Run(spaced, func(t *testing.T) {})     // want `^subtest name "named constant" contains a space;`
}

func TestTable(t *testing.T) {
	tests := []struct {
		name string
		want int
	}{
		{name: "has space", want: 1}, // want `^subtest name "has space" contains a space;`
		{"positional row", 2},        // want `^subtest name "positional row" contains a space;`
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { _ = tt.want })
	}
}

func TestMap(t *testing.T) {
	for name, tc := range map[string]struct{ want int }{
		"map key": {want: 1}, // want `^subtest name "map key" contains a space;`
	} {
		t.Run(name, func(t *testing.T) { _ = tc.want })
	}
}

// The tests below use the name for more than the subtest, so renaming the
// literal would change what they test: no fix.

func TestNameIsInput(t *testing.T) {
	for _, tt := range []struct{ name string }{
		{name: "input value"}, // want `^subtest name "input value" contains a space;`
	} {
		t.Run(tt.name, func(t *testing.T) { _ = len(tt.name) })
	}
}

func check(t *testing.T, row struct{ name string }) { t.Helper() }

func TestRowPassed(t *testing.T) {
	for _, tt := range []struct{ name string }{
		{name: "whole row"}, // want `^subtest name "whole row" contains a space;`
	} {
		t.Run(tt.name, func(t *testing.T) { check(t, tt) })
	}
}

func TestTableReadElsewhere(t *testing.T) {
	tests := []struct{ name string }{
		{name: "read twice"}, // want `^subtest name "read twice" contains a space;`
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {})
	}
	_ = tests[0].name
}

func TestMapKeyIsInput(t *testing.T) {
	for in, tc := range map[string]struct{ want int }{
		"a b": {want: 3}, // want `^subtest name "a b" contains a space;`
	} {
		t.Run(in, func(t *testing.T) { _ = len(in) == tc.want })
	}
}

func TestMapKeyCollides(t *testing.T) {
	for name, tc := range map[string]struct{ want int }{
		"x y": {want: 1}, // want `^subtest name "x y" contains a space;`
		"x_y": {want: 2},
	} {
		t.Run(name, func(t *testing.T) { _ = tc.want })
	}
}
