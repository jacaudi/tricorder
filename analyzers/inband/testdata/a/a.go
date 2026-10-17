package a

import (
	"slices"
	"strconv"
	"strings"
)

// -1 under e != nil, in a declaration.
func port(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return -1 // want `^returns -1 to signal failure in band; add an error or ok result so callers can't mistake it for a value \(Google style: in-band errors\)$`
	}
	return n
}

// "" under !ok.
func scheme(u string) string {
	before, _, ok := strings.Cut(u, "://")
	if !ok {
		return "" // want `^returns "" to signal failure in band; add an error or ok result so callers can't mistake it for a value \(Google style: in-band errors\)$`
	}
	return before
}

// "" under e != nil, and -1 under !ok.
func name(load func() (string, error)) string {
	s, err := load()
	if err != nil {
		return "" // want `^returns "" to signal failure in band;`
	}
	return s
}

func index(m map[string]int, k string) int {
	i, ok := m[k]
	if !ok {
		return -1 // want `^returns -1 to signal failure in band;`
	}
	return i
}

// The if may declare its variables, and the return need not be the body's
// only statement.
func atoi(s string) int {
	if n, err := strconv.Atoi(s); err != nil {
		println("bad number")
		return -1 // want `^returns -1 to signal failure in band;`
	} else {
		return n
	}
}

// Any integer or string type, named or not, and any constant with the value.
type Code int

const notFound = -1

func code(m map[string]Code, k string) Code {
	c, ok := m[k]
	if !ok {
		return -1 // want `^returns -1 to signal failure in band;`
	}
	return c
}

func parse64(s string) int64 {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return notFound // want `^returns -1 to signal failure in band;`
	}
	return n
}

type Label string

func label(m map[int]Label, k int) Label {
	l, ok := m[k]
	if !ok {
		return "" // want `^returns "" to signal failure in band;`
	}
	return l
}

// e is any value whose type implements error, a concrete one included.
type parseError struct{}

func (*parseError) Error() string { return "parse" }

func check(s string) *parseError { return nil }

func level(s string) int {
	if perr := check(s); perr != nil {
		return -1 // want `^returns -1 to signal failure in band;`
	}
	return len(s)
}

// Function literals are checked as functions of their own.
var atoiLit = func(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return -1 // want `^returns -1 to signal failure in band;`
	}
	return n
}

func outer(env map[string]string) (int, error) {
	get := func(k string) string {
		v, ok := env[k]
		if !ok {
			return "" // want `^returns "" to signal failure in band;`
		}
		return v
	}
	return len(get("HOME")), nil
}

// More than one result: -1 beside an error is not in band.
func portErr(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return -1, err
	}
	return n, nil
}

func cut(u string) (string, bool) {
	before, _, ok := strings.Cut(u, "://")
	if !ok {
		return "", false
	}
	return before, true
}

// Compound conditions.
func strictPort(s string, strict bool) int {
	n, err := strconv.Atoi(s)
	if err != nil && strict {
		return -1
	}
	return n
}

func nonEmpty(m map[string]string, k string) string {
	v, ok := m[k]
	if !ok || v == "-" {
		return ""
	}
	return v
}

// Exactly e != nil and !ok: not nil != e, a field or a call.
func reversed(s string) int {
	n, err := strconv.Atoi(s)
	if nil != err {
		return -1
	}
	return n
}

type cache struct {
	ok  bool
	val string
}

func (c *cache) get() string {
	if !c.ok {
		return ""
	}
	return c.val
}

const strict = false

func constGuard(s string) string {
	if !strict {
		return ""
	}
	return s
}

func valid(s string) bool { return s != "" }

func checked(s string) string {
	if !valid(s) {
		return ""
	}
	return s
}

// A comparator: two parameters of one type and an int result, where -1
// means "less".
func compareVersions(a, b string) int {
	va, err := strconv.Atoi(a)
	if err != nil {
		return -1
	}
	vb, _ := strconv.Atoi(b)
	return va - vb
}

func sortByPort(hosts []string) int {
	slices.SortFunc(hosts, func(a, b string) int {
		pa, err := strconv.Atoi(a)
		if err != nil {
			return -1
		}
		pb, _ := strconv.Atoi(b)
		return pa - pb
	})
	return len(hosts)
}

// Any other returned value.
func others(s string, m map[string]string) []any {
	zero := func() int {
		n, err := strconv.Atoi(s)
		if err != nil {
			return 0
		}
		return n
	}
	minus2 := func() int {
		n, err := strconv.Atoi(s)
		if err != nil {
			return -2
		}
		return n
	}
	none := func() string {
		v, ok := m[s]
		if !ok {
			return "none"
		}
		return v
	}
	variable := func() int {
		n, err := strconv.Atoi(s)
		if err != nil {
			return n
		}
		return n + 1
	}
	return []any{zero, minus2, none, variable}
}

// Neither integer nor string.
func ratio(s string) float64 {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return -1
	}
	return f
}

// A return nested deeper than a top-level statement of the if body.
func nested(s string, strict bool) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		if strict {
			return -1
		}
		return 0
	}
	return n
}

func block(m map[string]string, k string) string {
	v, ok := m[k]
	if !ok {
		{
			return ""
		}
	}
	return v
}

// The else branch is not the guarded body.
func inverted(m map[string]int, k string) int {
	i, ok := m[k]
	if ok {
		return i
	} else {
		return -1
	}
}
