package a

import "strings"

type bytesAlias = []byte

// A parameter compared with nil, either way round, either operator.
func param(s []string) bool {
	return s == nil // want `tests slice emptiness with s == nil; use len\(s\) == 0 \(Uber: nil is a valid slice\)`
}

func notNil(s []string) bool {
	return s != nil // want `tests slice emptiness with s != nil; use len\(s\) != 0 \(Uber: nil is a valid slice\)`
}

func nilFirst(s []int) bool {
	return nil == s // want `tests slice emptiness with nil == s; use len\(s\) == 0`
}

func parens(s []int) (bool, bool) {
	return (s) == (nil), (s == nil) // want `tests slice emptiness with \(s\) == \(nil\); use len\(s\) == 0` `tests slice emptiness with s == nil; use len\(s\) == 0`
}

// Each comparison is its own report, in a condition or not.
func twice(a, b []int) bool {
	if a == nil && b != nil { // want `tests slice emptiness with a == nil; use len\(a\) == 0` `tests slice emptiness with b != nil; use len\(b\) != 0`
		return true
	}
	return false
}

// A generic slice is an unnamed slice type.
func generic[T any](s []T) bool {
	return s == nil // want `tests slice emptiness with s == nil; use len\(s\) == 0`
}

// An alias of an unnamed slice type is that slice type.
func alias(b bytesAlias) bool {
	return b == nil // want `tests slice emptiness with b == nil; use len\(b\) == 0`
}

// A local with no call among its values.
func locals(in []string) []string {
	lit := []string{"a"}
	if lit == nil { // want `tests slice emptiness with lit == nil; use len\(lit\) == 0`
		return nil
	}
	var zero []string
	if zero != nil { // want `tests slice emptiness with zero != nil; use len\(zero\) != 0`
		return nil
	}
	copied := in
	if copied == nil { // want `tests slice emptiness with copied == nil; use len\(copied\) == 0`
		return nil
	}
	var declared []string = in
	if declared == nil { // want `tests slice emptiness with declared == nil; use len\(declared\) == 0`
		return nil
	}
	first, second := in, lit
	if first == nil || second == nil { // want `tests slice emptiness with first == nil; use len\(first\) == 0` `tests slice emptiness with second == nil; use len\(second\) == 0`
		return nil
	}
	return nil
}

// A conversion is a type conversion, not a call (Ruling).
func conversion(s string) bool {
	b := []byte(s)
	return b == nil // want `tests slice emptiness with b == nil; use len\(b\) == 0`
}

// A comma-ok form is not a call.
func commaOK(m map[string][]int, k string) bool {
	v, ok := m[k]
	return ok && v == nil // want `tests slice emptiness with v == nil; use len\(v\) == 0`
}

// A range variable over a variable is not assigned from a call (Ruling); like
// a parameter, its value comes from elsewhere.
func ranged(rows [][]int) int {
	n := 0
	for _, row := range rows {
		if row == nil { // want `tests slice emptiness with row == nil; use len\(row\) == 0`
			n++
		}
	}
	return n
}

// A function literal's parameter, and a local of the enclosing function used
// in the literal.
func closures(in []string) func([]string) bool {
	local := []string{"x"}
	_ = func() bool {
		return local == nil // want `tests slice emptiness with local == nil; use len\(local\) == 0`
	}
	return func(s []string) bool {
		return s == nil // want `tests slice emptiness with s == nil; use len\(s\) == 0`
	}
}

// A function literal outside any declared function is its own function.
var literal = func(s []string) bool {
	return s == nil // want `tests slice emptiness with s == nil; use len\(s\) == 0`
}

// The call on a different variable does not exempt this one.
func otherCall(in []string) bool {
	parts := strings.Split("a,b", ",")
	_ = parts
	return in == nil // want `tests slice emptiness with in == nil; use len\(in\) == 0`
}

// A type-switch value from a variable is not a call result.
func typeSwitch(v any) bool {
	switch s := v.(type) {
	case []string:
		return s == nil // want `tests slice emptiness with s == nil; use len\(s\) == 0`
	}
	return false
}
