package a

// From Go 1.22 each iteration has its own k and v, as each predicate call
// does, so a closure in the condition is judged by what it writes.

type key struct {
	n     int
	inner part
}

type part struct{ n int }

type ref struct{ p *part }

func readsOnly(m map[string]int) {
	for k, v := range m { // want `^loop deletes the entries of m that match a condition; use maps\.DeleteFunc\(m, <predicate>\) \(Go 1\.21\)$`
		if func() bool { return v > len(k) }() {
			delete(m, k)
		}
	}
}

func writesThroughPointer(m map[ref]int) {
	for k := range m { // want `use maps\.DeleteFunc\(m, <predicate>\)`
		if func() bool { k.p.n++; return true }() {
			delete(m, k)
		}
	}
}

func writesSliceElement(m map[string][]byte) {
	for k, v := range m { // want `use maps\.DeleteFunc\(m, <predicate>\)`
		if func() bool { v[0] = 0; return true }() {
			delete(m, k)
		}
	}
}

func writesOther(m map[string]int, n int) {
	for k := range m { // want `use maps\.DeleteFunc\(m, <predicate>\)`
		if func() bool { n++; return len(k) > n }() {
			delete(m, k)
		}
	}
}

func assignsKey(m map[string]int) {
	for k := range m {
		if func() bool { k = "y"; return true }() {
			delete(m, k)
		}
	}
}

func incrementsValue(m map[string]int) {
	for k, v := range m {
		if func() bool { v++; return v > 3 }() {
			delete(m, k)
		}
	}
}

func writesKeyField(m map[key]int) {
	for k := range m {
		if func() bool { k.n++; return true }() {
			delete(m, k)
		}
	}
}

func assignsKeyField(m map[key]int) {
	for k := range m {
		if func() bool { k.inner.n = 1; return true }() {
			delete(m, k)
		}
	}
}

func rangeAssignsKey(m, other map[string]int) {
	for k := range m {
		if func() bool {
			for k = range other {
			}
			return true
		}() {
			delete(m, k)
		}
	}
}

func rangeAssignsValue(m map[string]int, xs []int) {
	for k, v := range m {
		if func() bool {
			for _, v = range xs {
			}
			return v > 0
		}() {
			delete(m, k)
		}
	}
}

func typeParamArrayKey[K ~[2]int](m map[K]int) {
	for k := range m {
		if func() bool { k[0] = 1; return true }() {
			delete(m, k)
		}
	}
}
