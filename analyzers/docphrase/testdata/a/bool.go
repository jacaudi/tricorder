// Package a is the docphrase fixture.
package a

// Flag is a defined bool type.
type Flag bool

// B aliases the predeclared bool.
type B = bool

// AFlag aliases a defined bool type.
type AFlag = Flag

// T has methods.
type T struct{}

// Even returns true if n is even.
func Even(n int) bool { return n%2 == 0 } // want `^doc says "returns true if"; describe a bool result with "reports whether" \(Go doc comments: functions\)$`

// Odd RETURNS True WHEN n is odd.
func Odd(n int) bool { return n%2 != 0 } // want `^doc says "RETURNS True WHEN"; describe a bool result with "reports whether" \(Go doc comments: functions\)$`

// Pos returns
// true if n is positive.
func Pos(n int) bool { return n > 0 } // want `^doc says "returns true if"; describe a bool result with "reports whether" \(Go doc comments: functions\)$`

// Spaced  returns   true  when n is zero.
func Spaced(n int) bool { return n == 0 } // want `^doc says "returns true when"; describe a bool result with "reports whether" \(Go doc comments: functions\)$`

// Same returns whether a equals b.
func Same(a, b int) bool { return a == b } // want `^doc says "returns whether"; describe a bool result with "reports whether" \(Go doc comments: functions\)$`

// Both returns whether or not a equals b; the leftmost phrase is quoted.
func Both(a, b int) bool { return a == b } // want `^doc says "returns whether"; describe a bool result with "reports whether" \(Go doc comments: functions\)$`

// Maybe reports whether or not n is set.
func Maybe(n int) bool { return n != 0 } // want `^doc says "whether or not"; describe a bool result with "reports whether" \(Go doc comments: functions\)$`

// Wins reports whether n is set. It returns true if so, and (a) wins over (b).
func Wins(n int) bool { return n != 0 } // want `^doc says "returns true if"; describe a bool result with "reports whether" \(Go doc comments: functions\)$`

// local returns true if n is set; an unexported function is reported for (a).
func local(n int) bool { return n != 0 } // want `^doc says "returns true if"; describe a bool result with "reports whether" \(Go doc comments: functions\)$`

// Named returns true if n is set.
func Named(n int) (ok bool) { return n != 0 } // want `^doc says "returns true if"; describe a bool result with "reports whether" \(Go doc comments: functions\)$`

// Generic returns true if v is the zero value.
func Generic[V comparable](v V) bool { var z V; return v == z } // want `^doc says "returns true if"; describe a bool result with "reports whether" \(Go doc comments: functions\)$`

// Value returns true if t is usable.
func (T) Value() bool { return true } // want `^doc says "returns true if"; describe a bool result with "reports whether" \(Go doc comments: functions\)$`

// Pointer returns true if t is usable.
func (*T) Pointer() bool { return true } // want `^doc says "returns true if"; describe a bool result with "reports whether" \(Go doc comments: functions\)$`

/* Block returns true if n is set. */
func Block(n int) bool { return n != 0 } // want `^doc says "returns true if"; describe a bool result with "reports whether" \(Go doc comments: functions\)$`

// Ready is true after start.
func Ready() bool { return true } // want `^doc of Ready does not say "reports whether"; describe a bool result with it \(Go doc comments: functions\)$`

// Done is true after stop.
func (*T) Done() bool { return true } // want `^doc of Done does not say "reports whether"; describe a bool result with it \(Go doc comments: functions\)$`

// Alias is true after stop; an alias of bool is bool.
func Alias() B { return true } // want `^doc of Alias does not say "reports whether"; describe a bool result with it \(Go doc comments: functions\)$`

// Typed returns true if n is set; the result is a defined type, not bool.
func Typed(n int) Flag { return n != 0 }

// Aliased is true after stop; an alias of a defined type is that type.
func Aliased() AFlag { return true }

// Has reports whether k is in s.
func Has(s map[string]bool, k string) bool { return s[k] }

// Has2 Reports Whether k is in s.
func Has2(s map[string]bool, k string) bool { return s[k] }

// Has3 reports
// whether k is in s.
func Has3(s map[string]bool, k string) bool { return s[k] }

// Has4 reports   whether k is in s.
func Has4(s map[string]bool, k string) bool { return s[k] }

// hidden is true after stop; an unexported function without the phrase is not reported.
func hidden() bool { return true }

func Undocumented() bool { return true }

//go:noinline
func DirectiveOnly() bool { return true }

// Pair returns true if n is set, but has two results.
func Pair(n int) (bool, error) { return n != 0, nil }

// Twin returns true if n is set, but has two results.
func Twin(n int) (a, b bool) { return n != 0, n == 0 }

// None returns true if n is set, but has no result.
func None(n int) {}

// Count returns true if n is set, but its result is an int.
func Count(n int) int { return n }

// Constrained returns true if v is set, but its result is a type parameter.
func Constrained[V ~bool](v V) V { return v }

// Checker documents interface methods, which are read like functions.
type Checker interface {
	// Check returns true if n is set.
	Check(n int) bool // want `^doc says "returns true if"; describe a bool result with "reports whether" \(Go doc comments: functions\)$`

	// Ready is true after start.
	Ready() bool // want `^doc of Ready does not say "reports whether"; describe a bool result with it \(Go doc comments: functions\)$`

	// local returns whether n is set; an unexported method is reported for (a).
	local(n int) bool // want `^doc says "returns whether"; describe a bool result with "reports whether" \(Go doc comments: functions\)$`

	// Has reports whether n is set.
	Has(n int) bool

	// quiet is true after start; an unexported method without the phrase is not reported.
	quiet() bool

	Undocumented() bool

	// Pair returns true if n is set, but has two results.
	Pair(n int) (bool, error)

	// Typed returns true if n is set, but its result is a defined type.
	Typed(n int) Flag

	// Other returns true if n is set, but is a different interface's embedded method set.
	Other

	// Alias is true after stop; an alias of bool is bool.
	Alias() B // want `^doc of Alias does not say "reports whether"; describe a bool result with it \(Go doc comments: functions\)$`
}

// Other is embedded in Checker.
type Other interface{ Other() int }

// Holder has an interface-typed field and function-local interface.
type Holder struct {
	in interface {
		// Inner returns true if n is set.
		Inner(n int) bool // want `^doc says "returns true if"; describe a bool result with "reports whether" \(Go doc comments: functions\)$`
	}
}

// Local declares an interface inside a function.
func Local() {
	type scoped interface {
		// Scoped is true after stop.
		Scoped() bool // want `^doc of Scoped does not say "reports whether"; describe a bool result with it \(Go doc comments: functions\)$`
	}
	_ = scoped(nil)
}

// Constraint is a type set whose terms have no name.
type Constraint interface {
	~int | ~string

	// Valid is true after start.
	Valid() bool // want `^doc of Valid does not say "reports whether"; describe a bool result with it \(Go doc comments: functions\)$`
}

// Literal is a variable of function type, not a function declaration.
//
// It returns true if n is set.
var Literal = func(n int) bool { return n != 0 }
