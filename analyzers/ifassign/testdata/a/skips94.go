package a

import "strings"

type holder struct{ name string }

// An else-if is not a plain else.
func elseIf(a, b bool) string {
	var s string
	if a {
		s = "a"
	} else if b {
		s = "b"
	}
	return s
}

// The if that is itself the else of another if has no statement position before it.
func chained(a, b bool) string {
	var s string
	if a {
		s = "a"
	} else if b {
		s = "b"
	} else {
		s = "c"
	}
	return s
}

func noElse(b bool) string {
	s := "no"
	if b {
		s = "yes"
	}
	return s
}

func withInit(in string) string {
	var s string
	if ok := in != ""; ok {
		s = "a"
	} else {
		s = "b"
	}
	return s
}

func twoStmtsInIf(b bool) (string, int) {
	var s string
	var n int
	if b {
		s = "a"
		n = 1
	} else {
		s = "b"
	}
	return s, n
}

func twoStmtsInElse(b bool) (string, int) {
	var s string
	var n int
	if b {
		s = "a"
	} else {
		s = "b"
		n = 2
	}
	return s, n
}

func differentVars(b bool) (string, string) {
	var s, t string
	if b {
		s = "a"
	} else {
		t = "b"
	}
	return s, t
}

// Both values reading the variable: the rewrite would read the new value.
func appendBoth(b bool, s []string) []string {
	if b {
		s = append(s, "a")
	} else {
		s = append(s, "b")
	}
	return s
}

func firstMentions(b bool, s string) string {
	if b {
		s = s + "a"
	} else {
		s = "b"
	}
	return s
}

func elseMentions(b bool, s string) string {
	if b {
		s = "a"
	} else {
		s = strings.TrimSpace(s)
	}
	return s
}

func elseMentionsCallFree(b bool, s string) string {
	if b {
		s = "a"
	} else {
		s = s + "b"
	}
	return s
}

// The else value is the new default, so a call in it runs eagerly.
func callInElse(b bool, in string) string {
	var s string
	if b {
		s = "a"
	} else {
		s = strings.ToLower(in)
	}
	return s
}

func receiveInElse(b bool, ch chan string) string {
	var s string
	if b {
		s = "a"
	} else {
		s = <-ch
	}
	return s
}

func literalInElse(b bool) func() {
	var fn func()
	if b {
		fn = nil
	} else {
		fn = func() {}
	}
	return fn
}

// A field or an element is not an identifier (the ruling: only identifiers).
func field(b bool, h *holder) {
	if b {
		h.name = "a"
	} else {
		h.name = "b"
	}
}

func element(b bool, m map[string]int, xs []int) {
	if b {
		m["k"] = 1
		xs[0] = 1
	} else {
		m["k"] = 2
	}
	if b {
		m["k"] = 1
	} else {
		m["k"] = 2
	}
	if b {
		xs[0] = 1
	} else {
		xs[0] = 2
	}
}

func opAssign(b bool) int {
	n := 0
	if b {
		n += 1
	} else {
		n += 2
	}
	return n
}

func definesNew(b bool) {
	if b {
		s := "a"
		_ = s
	} else {
		s := "b"
		_ = s
	}
}

func blanks(b bool) {
	if b {
		_ = "a"
	} else {
		_ = "b"
	}
}

func parallel(b bool) (int, int) {
	var x, y int
	if b {
		x, y = 1, 2
	} else {
		x, y = 3, 4
	}
	return x, y
}

// The condition reads the variable before either branch writes it.
func condMentions(s string) string {
	if s == "" {
		s = "empty"
	} else {
		s = "full"
	}
	return s
}

func otherElse(b bool) string {
	var s string
	if b {
		s = "a"
	} else {
		return "b"
	}
	return s
}
