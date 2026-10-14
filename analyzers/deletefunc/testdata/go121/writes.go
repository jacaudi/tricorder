package a

// A condition that can change the key or value, explicitly or through an
// implicit &, is not reported: maps.DeleteFunc passes its own copies.

type key struct {
	n     int
	inner part
}

type part struct{ n int }

func (k *key) norm() bool  { k.n = 0; return true }
func (p *part) norm() bool { p.n = 0; return true }
func (k key) plain() bool  { return k.n > 0 }

func keepKey(*key) bool  { return true }
func keepPart(*part) bool { return true }
func normalize([]byte) bool { return true }

func pointerMethodOnKey(m map[key]int) {
	for k := range m {
		if k.norm() {
			delete(m, k)
		}
	}
}

func pointerMethodOnKeyField(m map[key]int) {
	for k := range m {
		if k.inner.norm() {
			delete(m, k)
		}
	}
}

func pointerMethodOnValue(m map[string]key) {
	for k, v := range m {
		if v.norm() {
			delete(m, k)
		}
	}
}

func addressOfKeyField(m map[key]int) {
	for k := range m {
		if keepPart(&k.inner) {
			delete(m, k)
		}
	}
}

func closureWritesKeyField(m map[key]int) {
	for k := range m {
		if func() bool { k.n++; return true }() {
			delete(m, k)
		}
	}
}

func closureAssignsKeyField(m map[key]int) {
	for k := range m {
		if func() bool { k.inner.n = 1; return true }() {
			delete(m, k)
		}
	}
}

func slicedArrayKey(m map[[4]byte]int) {
	for k := range m {
		if normalize(k[:]) {
			delete(m, k)
		}
	}
}

func slicedArrayValue(m map[string][4]byte) {
	for k, v := range m {
		if normalize(v[:]) {
			delete(m, k)
		}
	}
}

// A value-receiver method and a pointer reached through a field copy no
// part of k: these are reported.

type ref struct{ p *part }

func valueMethodOnKey(m map[key]int) {
	for k := range m { // want `use maps.DeleteFunc\(m, <predicate>\)`
		if k.plain() {
			delete(m, k)
		}
	}
}

func methodThroughPointerField(m map[ref]int) {
	for k := range m { // want `use maps.DeleteFunc\(m, <predicate>\)`
		if k.p.norm() {
			delete(m, k)
		}
	}
}

func addressOfOther(m map[key]int, other key) {
	for k := range m { // want `use maps.DeleteFunc\(m, <predicate>\)`
		if keepKey(&other) && k.n > 0 {
			delete(m, k)
		}
	}
}

type viaEmbedded struct{ *part }

func promotedThroughPointer(m map[viaEmbedded]int) {
	for k := range m { // want `use maps.DeleteFunc\(m, <predicate>\)`
		if k.norm() {
			delete(m, k)
		}
	}
}

func sliceValue(m map[string][]byte) {
	for k, v := range m { // want `use maps.DeleteFunc\(m, <predicate>\)`
		if normalize(v[:]) {
			delete(m, k)
		}
	}
}

// A type-parameter key may be an array: slicing it takes its address.
func tpFill([]byte) bool { return true }

func typeParamArrayKey[K ~[2]byte](m map[K]int) {
	for k := range m {
		if tpFill(k[:]) {
			delete(m, k)
		}
	}
}
