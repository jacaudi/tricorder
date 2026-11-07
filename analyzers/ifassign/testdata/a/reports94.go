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
