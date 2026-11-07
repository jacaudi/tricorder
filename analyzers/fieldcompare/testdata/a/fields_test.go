package a

import "testing"

type nested struct{ In point }

type pair struct{ W, X, Y, Z int }

// Three fields in one condition.
func TestOneCondition(t *testing.T) {
	got, want := point{}, point{}
	if got.X != want.X || got.Y != want.Y || got.Z != want.Z { // want `compares 3 fields of got and want one by one; compare the whole value \(Go test comments: compare full structures\)`
		t.Error("differ")
	}
}

// Separate ifs, joined by && elsewhere, either operand order: reported once,
// at the first, which also names the variables in source order.
func TestSeparateIfs(t *testing.T) {
	got, want := point{}, point{}
	if want.X != got.X { // want `compares 3 fields of want and got one by one`
		t.Error("x")
	}
	if got.Y == want.Y && got.Z != want.Z {
		t.Error("yz")
	}
}

// The message counts the distinct fields.
func TestFourFields(t *testing.T) {
	a, b := pair{}, pair{}
	if a.W != b.W || a.X != b.X || a.Y != b.Y { // want `compares 4 fields of a and b one by one`
		t.Error("wxy")
	}
	if a.Z == b.Z {
		t.Error("z")
	}
}

// Two fields are fine.
func TestTwoFields(t *testing.T) {
	got, want := point{}, point{}
	if got.X != want.X || got.Y != want.Y {
		t.Error("differ")
	}
}

// The same field three times is one field.
func TestSameField(t *testing.T) {
	got, want := point{}, point{}
	if got.X != want.X {
		t.Error("x")
	}
	if got.X == want.X && got.X != want.X {
		t.Error("x again")
	}
}

// Fields of different variable pairs do not add up.
func TestDifferentPairs(t *testing.T) {
	a, b, c, d := point{}, point{}, point{}, point{}
	if a.X != b.X || a.Y != c.Y || a.Z != d.Z || c.X != b.X || c.Y != b.Y {
		t.Error("differ")
	}
}

// Only a.X == b.X (the same field on both sides) counts.
func TestDifferentFieldNames(t *testing.T) {
	a, b := point{}, point{}
	if a.X != b.Y || a.Y != b.Z || a.Z != b.X {
		t.Error("differ")
	}
}

// Only == and != count.
func TestOtherOperators(t *testing.T) {
	a, b := point{}, point{}
	if a.X < b.X || a.Y > b.Y || a.Z <= b.Z || a.X >= b.X {
		t.Error("differ")
	}
	if a.X != b.X || a.Y != b.Y || a.Z < b.Z {
		t.Error("differ")
	}
}

// Fields of one variable are not a comparison between two variables.
func TestOneVariable(t *testing.T) {
	a := point{}
	if a.X == a.X || a.Y == a.Y || a.Z == a.Z {
		t.Error("same")
	}
}

// Ruling: only a direct ident.Field counts, so a selector chain does not.
func TestSelectorChain(t *testing.T) {
	a, b := nested{}, nested{}
	if a.In.X != b.In.X || a.In.Y != b.In.Y || a.In.Z != b.In.Z {
		t.Error("differ")
	}
}

// A function literal belongs to the test function that holds it.
func TestFuncLiteral(t *testing.T) {
	got, want := point{}, point{}
	if got.X != want.X { // want `compares 3 fields of got and want one by one`
		t.Error("x")
	}
	check := func() {
		if got.Y != want.Y || got.Z != want.Z {
			t.Error("yz")
		}
	}
	check()
}

// Comparisons in two functions do not add up.
func TestSplitAcrossFunctions(t *testing.T) {
	got, want := point{}, point{}
	if got.X != want.X || got.Y != want.Y {
		t.Error("xy")
	}
}

func TestSplitAcrossFunctionsToo(t *testing.T) {
	got, want := point{}, point{}
	if got.Z != want.Z {
		t.Error("z")
	}
}

// Pointers work like values, and two pairs report once each.
func TestTwoPairs(t *testing.T) {
	a, b, c := &point{}, &point{}, &point{}
	if a.X != b.X || a.Y != b.Y || a.Z != b.Z { // want `compares 3 fields of a and b one by one`
		t.Error("ab")
	}
	if a.X != c.X || a.Y != c.Y || a.Z != c.Z { // want `compares 3 fields of a and c one by one`
		t.Error("ac")
	}
}

// A package-level variable is a variable like any other.
var global = point{}

func TestPackageLevelVariable(t *testing.T) {
	a := point{}
	if global.X != a.X || global.Y != a.Y || global.Z != a.Z { // want `compares 3 fields of global and a one by one`
		t.Error("differ")
	}
}

// Parentheses do not hide a field.
func TestParenthesized(t *testing.T) {
	got, want := point{}, point{}
	if (got.X) != (want).X || got.Y != (want.Y) || (got).Z != want.Z { // want `compares 3 fields of got and want one by one`
		t.Error("differ")
	}
}
