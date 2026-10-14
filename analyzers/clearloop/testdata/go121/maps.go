package a

import "strings"

type Cache struct {
	m     map[string]int
	items []int
}

type Set map[string]struct{}

type floatKey struct{ f float64 }

type wrapped struct {
	name string
	k    [2]floatKey
}

func positives(m map[string]int, c *Cache, nested map[string]map[int]bool, set Set, ids map[int][]string) {
	for k := range m { // want `^loop deletes every key of m one at a time; use clear\(m\) \(Go 1.21\)$`
		delete(m, k)
	}
	for k := range c.m { // want `use clear\(c\.m\)`
		delete(c.m, k)
	}
	for k := range nested["x"] { // want `use clear\(nested\["x"\]\)`
		delete(nested["x"], k)
	}
	for k := range set { // want `use clear\(set\)`
		delete(set, k)
	}
	for k, _ := range ids { // want `use clear\(ids\)`
		delete(ids, k)
	}
	for k := range m { // want `use clear\(m\)`
		delete((m), k)
	}
}

func notMaps(m map[string]int, other map[string]int, c *Cache) {
	var outer string
	for outer = range m { // assigned, not defined: outer outlives the loop
		delete(m, outer)
	}
	_ = outer
	for k := range m { // deletes from a different map
		delete(other, k)
	}
	for k := range m { // deletes a different key
		delete(m, strings.ToUpper(k))
	}
	for k := range m { // more than the delete
		delete(m, k)
		c.items = append(c.items, 1)
	}
	for k := range m { // conditional
		if len(k) > 2 {
			delete(m, k)
		}
	}
	for k, v := range m { // value is read
		_ = v
		delete(m, k)
	}
	for k := range getMap() { // the range expression has an effect
		delete(getMap(), k)
	}
	for k := range m {
		delete(m, k)
		break
	}
}

func getMap() map[string]int { return nil }

func shadowed(m map[string]int) {
	delete := func(map[string]int, string) {}
	for k := range m { // delete is not the builtin
		delete(m, k)
	}
}

func shadowedClear(m map[string]int) {
	clear := 1
	_ = clear
	for k := range m { // clear is not the builtin here, so clear(m) would not compile
		delete(m, k)
	}
}

// NaN keys are never found by delete, so a delete loop leaves them in the map
// and clear removes them: key types that may hold NaN are not reported.
func nanKeys(f map[float64]int, c map[complex128]int, i map[any]bool, w map[wrapped]bool, fk map[floatKey]int, arr map[[2]float32]int) {
	for k := range f {
		delete(f, k)
	}
	for k := range c {
		delete(c, k)
	}
	for k := range i {
		delete(i, k)
	}
	for k := range w {
		delete(w, k)
	}
	for k := range fk {
		delete(fk, k)
	}
	for k := range arr {
		delete(arr, k)
	}
}

func generic[K comparable, V any](m map[K]V) {
	for k := range m { // K may be a float type
		delete(m, k)
	}
}

func genericString[M ~map[string]int](m M) {
	for k := range m { // type parameters are skipped
		delete(m, k)
	}
}

type ptrKey map[*int]bool

func pointerKeys(p ptrKey, ch map[chan int]bool, b map[bool]int, s map[string][]int) {
	for k := range p { // want `use clear\(p\)`
		delete(p, k)
	}
	for k := range ch { // want `use clear\(ch\)`
		delete(ch, k)
	}
	for k := range b { // want `use clear\(b\)`
		delete(b, k)
	}
	for k := range s { // want `use clear\(s\)`
		delete(s, k)
	}
}
