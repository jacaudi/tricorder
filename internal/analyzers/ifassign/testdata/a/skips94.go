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

var counter int

func next() bool { return true }

// A default that can panic must not run before the test that guards it.
func panics(p *point, xs []int, arr [4]int, pa *[4]int, str string, a, b int, v any, q *int, i int) {
	var name string
	if p == nil {
		name = ""
	} else {
		name = p.name
	}
	var first int
	if len(xs) == 0 {
		first = -1
	} else {
		first = xs[0]
	}
	if i >= len(arr) {
		first = 0
	} else {
		first = arr[i]
	}
	if pa == nil {
		first = 0
	} else {
		first = pa[i]
	}
	var by byte
	if str == "" {
		by = 0
	} else {
		by = str[0]
	}
	var quo int
	if b == 0 {
		quo = 0
	} else {
		quo = a / b
	}
	if b == 0 {
		quo = 0
	} else {
		quo = a % b
	}
	var s string
	if v == nil {
		s = ""
	} else {
		s = v.(string)
	}
	var n int
	if q == nil {
		n = 0
	} else {
		n = *q
	}
	var tail []int
	if len(xs) == 0 {
		tail = nil
	} else {
		tail = xs[1:]
	}
	_, _, _, _, _, _, _ = name, first, by, quo, s, n, tail
}

// A call in the condition may change what the default reads.
func callCondReads(b int) int {
	var n int
	if next() {
		n = 1
	} else {
		n = counter + b
	}
	return n
}

// A call in the condition may read a package-level variable.
func callCondGlobal() {
	if next() {
		counter = 1
	} else {
		counter = 2
	}
}

func callCondNonConstant(b int) int {
	var n int
	if next() {
		n = 1
	} else {
		n = b
	}
	return n
}

func shiftSigned(b bool, x, k int) int {
	var n int
	if b {
		n = 0
	} else {
		n = x << k
	}
	return n
}

func compareInterfaces(b bool, x, y any) bool {
	var eq bool
	if b {
		eq = false
	} else {
		eq = x == y
	}
	return eq
}

// A call in the condition can reach a local through a closure.
func callReachesByClosure(check func(func() bool) bool) int {
	x := 0
	f := func() bool { return x == 0 }
	if check(f) {
		x = 1
	} else {
		x = 2
	}
	return x
}

// A call in the condition can reach a local through its address.
func callReachesByPointer(check func(*int) bool) int {
	x := 0
	p := &x
	if check(p) {
		x = 1
	} else {
		x = 2
	}
	return x
}

// With no call in the condition, an escaped variable can still be read
// through its address, and the rewrite would show the condition the default.
func condReadsByPointer() int {
	x := 0
	p := &x
	if *p == 0 {
		x = 1
	} else {
		x = 2
	}
	return x
}

func condReadsGlobalByPointer() {
	p := &counter
	if *p == 0 {
		counter = 1
	} else {
		counter = 2
	}
}

func condReadsByIndex(xs []int) []int {
	s := xs
	p := &s
	if (*p)[0] == 0 {
		s = nil
	} else {
		s = xs
	}
	return s
}
