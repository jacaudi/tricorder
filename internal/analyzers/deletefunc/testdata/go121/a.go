package a

import "strings"

type Cache struct {
	items map[string]int
	inner struct{ m map[int]bool }
}

type Named map[string]int

func limit() int { return 3 }

func shouldDrop(k string, v int) bool { return v < 0 }

var global = map[string]int{}

func flagged(m map[string]int, c *Cache, n Named, k0 string) {
	for k, v := range m { // want `^loop deletes the entries of m that match a condition; use maps\.DeleteFunc\(m, <predicate>\) \(Go 1\.21\)$`
		if v < 0 {
			delete(m, k)
		}
	}
	for k := range m { // want `use maps\.DeleteFunc\(m, <predicate>\)`
		if strings.HasPrefix(k, "tmp-") {
			delete(m, k)
		}
	}
	for k, _ := range m { // want `use maps\.DeleteFunc\(m, <predicate>\)`
		if k == k0 {
			delete(m, k)
		}
	}
	for k, v := range c.items { // want `^loop deletes the entries of c\.items that match a condition; use maps\.DeleteFunc\(c\.items, <predicate>\)`
		if shouldDrop(k, v) {
			delete(c.items, k)
		}
	}
	for k := range c.inner.m { // want `use maps\.DeleteFunc\(c\.inner\.m, <predicate>\)`
		if k > 3 {
			delete(c.inner.m, k)
		}
	}
	for k, v := range n { // want `use maps\.DeleteFunc\(n, <predicate>\)`
		if v > limit() {
			delete(n, k)
		}
	}
	for k, v := range m { // want `use maps\.DeleteFunc\(m, <predicate>\)`
		if -v > 3 {
			delete(m, k)
		}
	}
	for k, v := range global { // want `use maps\.DeleteFunc\(global, <predicate>\)`
		if v == 0 {
			delete(global, k)
		}
	}
	// Below Go 1.22 the loop shares one k and v across iterations, so a
	// closure that mentions them is skipped (the go122 module reports it).
	for k, v := range m {
		if func() bool { return v > len(k) }() {
			delete(m, k)
		}
	}
	// Parenthesized operands name the same map and key.
	for k := range (m) { // want `use maps\.DeleteFunc\(m, <predicate>\)`
		if len(k) > 3 {
			delete((m), (k))
		}
	}
	// The condition may read k, v and the map itself; only writes to k or v matter.
	for k, v := range m { // want `use maps\.DeleteFunc\(m, <predicate>\)`
		if m[k+"x"] > v {
			delete(m, k)
		}
	}
}

func notFlagged(m, other map[string]int, c *Cache, get func() map[string]int, s []int, k0 string, mm map[string]map[string]int) {
	// Another statement in the loop body.
	for k, v := range m {
		if v < 0 {
			delete(m, k)
		}
		k0 = k
	}
	// Else branch.
	for k, v := range m {
		if v < 0 {
			delete(m, k)
		} else {
			_ = v
		}
	}
	// Init statement in the if.
	for k := range m {
		if v := m[k]; v < 0 {
			delete(m, k)
		}
	}
	// More than the delete in the if body.
	for k, v := range m {
		if v < 0 {
			delete(m, k)
			k0 = k
		}
	}
	// The if body is not a call.
	for k, v := range m {
		if v < 0 {
			k0 = k
		}
	}
	// The if body calls something other than delete.
	for k, v := range m {
		if v < 0 {
			println(k)
		}
	}
	// The if body is an expression statement that is not a call.
	for k, v := range m {
		if v < 0 {
			<-done(k)
		}
	}
	// Deleting from a different map.
	for k, v := range m {
		if v < 0 {
			delete(other, k)
		}
	}
	// Deleting a different key.
	for _, v := range m {
		if v < 0 {
			delete(m, k0)
		}
	}
	// Deleting the value, not the key.
	for k, v := range other {
		if k == "" {
			delete(m, k0+string(rune(v)))
		}
	}
	// The map operand is a call, so naming it twice is not provably the same map.
	for k := range get() {
		if k == "" {
			delete(get(), k)
		}
	}
	// The map operand is an index expression, not a reference.
	for k := range mm["x"] {
		if k == "" {
			delete(mm["x"], k)
		}
	}
	// Assignment form reuses outer variables.
	var k string
	for k = range m {
		if k == "x" {
			delete(m, k)
		}
	}
	// The condition writes the key through its address.
	for k, v := range m {
		if clobber(&k) && v > 0 {
			delete(m, k)
		}
	}
	// The condition takes the value's address.
	for k, v := range m {
		if keep(&v) {
			delete(m, k)
		}
	}
	// The condition assigns the key in a closure.
	for k := range m {
		if func() bool { k = "y"; return true }() {
			delete(m, k)
		}
	}
	// The condition increments the value in a closure.
	for k, v := range m {
		if func() bool { v++; return v > 3 }() {
			delete(m, k)
		}
	}
	// The condition decrements the value in a closure.
	for k, v := range m {
		if func() bool { v--; return v > 3 }() {
			delete(m, k)
		}
	}
	// Not a map.
	for i := range s {
		if s[i] < 0 {
			delete(c.items, "x")
		}
	}
	// A shadowed delete is not the builtin.
	delete := func(map[string]int, string) {}
	for k, v := range m {
		if v < 0 {
			delete(m, k)
		}
	}
}

// The negated and continue forms are ignored (design §5.5).
func otherForms(m map[string]int) {
	for k, v := range m {
		if v >= 0 {
			continue
		}
		delete(m, k)
	}
}

func clobber(*string) bool { return false }

func keep(*int) bool { return false }

func done(string) chan struct{} { return nil }

func typeParam[M ~map[string]int](m M) {
	for k, v := range m {
		if v < 0 {
			delete(m, k)
		}
	}
}
