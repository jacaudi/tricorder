package a

import "strings"

var global string

func plain(b bool) string {
	var s string
	if b { // want `assigns s in both branches; assign the else value first and drop the else \(Uber: unnecessary else\)`
		s = "yes"
	} else {
		s = "no"
	}
	return s
}

// The first value may run a call: it stays in the if.
func callInIf(b bool, in string) string {
	var s string
	if b { // want `assigns s in both branches; assign the else value first and drop the else`
		s = strings.ToUpper(in)
	} else {
		s = "none"
	}
	return s
}

// The else value may read other variables, and len and conversions are not calls.
func readsOthers(b bool, in, def string) (string, int) {
	var s string
	if b { // want `assigns s in both branches`
		s = in
	} else {
		s = def
	}
	var n int
	if b { // want `assigns n in both branches`
		n = 1
	} else {
		n = len(in) + int(int64(2))
	}
	return s, n
}

// The condition may run a call, since it stays where it is.
func callInCond(in string) string {
	var s string
	if strings.HasPrefix(in, "x") { // want `assigns s in both branches`
		s = "x"
	} else {
		s = "y"
	}
	return s
}

// A package-level variable is an identifier too.
func pkgVar(b bool) {
	if b { // want `assigns global in both branches`
		global = "a"
	} else {
		global = "b"
	}
}

// An if in a case clause, in a loop and in a literal is found.
func nested(xs []bool, mode int) {
	for _, b := range xs {
		var s string
		switch mode {
		case 1:
			if b { // want `assigns s in both branches`
				s = "a"
			} else {
				s = "b"
			}
		}
		_ = func() string {
			var t string
			if b { // want `assigns t in both branches`
				t = "a"
			} else {
				t = "b"
			}
			return t
		}
		_ = s
	}
}

// A plain if is found next to another if.
func beforeOtherIf(a bool) string {
	var s string
	if a { // want `assigns s in both branches`
		s = "a"
	} else {
		s = "b"
	}
	if !a {
		s += "!"
	}
	return s
}

type point struct{ name string }

// Values that cannot panic or change: a map read, a field of a value, a
// division by a non-zero constant, float division, a shift by an unsigned
// count, a comparison with nil.
func safeValues(b bool, m map[string]int, pt point, n int, f, g float64, u uint, e error) (int, string, float64, int, bool) {
	var a int
	if b { // want `assigns a in both branches`
		a = 0
	} else {
		a = m["k"]
	}
	var name string
	if b { // want `assigns name in both branches`
		name = ""
	} else {
		name = pt.name
	}
	var q float64
	if g == 0 { // want `assigns q in both branches`
		q = 0
	} else {
		q = f / g
	}
	var h int
	if b { // want `assigns h in both branches`
		h = 0
	} else {
		h = n/2 + n%3 + n<<u
	}
	var isNil bool
	if b { // want `assigns isNil in both branches`
		isNil = true
	} else {
		isNil = e == nil
	}
	return a, name, q, h, isNil
}

// A call in the condition may read the variable through a closure or a
// pointer, so only a constant default hoists, and only into a local.
func callCondConstant(next func() bool) (int, *point) {
	var n int
	if next() { // want `assigns n in both branches`
		n = 1
	} else {
		n = 2
	}
	var p *point
	if next() { // want `assigns p in both branches`
		p = &point{}
	} else {
		p = nil
	}
	return n, p
}

// With no call in the condition, nothing can reach the variable in between,
// escaped or not.
func escapedNoCall(b bool) int {
	x := 0
	f := func() int { return x }
	p := &x
	if b { // want `assigns x in both branches`
		x = 1
	} else {
		x = 2
	}
	return f() + *p
}

// A local the call cannot reach stays reportable beside one it can.
func callCondOtherEscapes(next func() bool) (int, int) {
	x, y := 0, 0
	f := func() int { return y }
	if next() { // want `assigns x in both branches`
		x = 1
	} else {
		x = 2
	}
	return x, f()
}

// An escaped variable stays reportable when the condition cannot read it
// through an alias: it compares other locals.
func escapedPlainCond(y int) int {
	x := 0
	p := &x
	if y == 0 { // want `assigns x in both branches`
		x = 1
	} else {
		x = 2
	}
	return x + *p
}
