package a

import (
	"errors"
	"strings"
)

type item struct {
	ID   int
	Name string
}

type Names []string

type Registry struct {
	items []item
	names Names
}

func isShort(s string) bool { return len(s) < 3 }

func next() string { return "" }

var errNotFound = errors.New("not found")

const notFound = -1

func indexForms(s []string, x string, fs []float64, f float64, bs [][]byte) int {
	for i, v := range s { // want `^loop returns the index of the first element of s equal to x, or -1; use slices\.Index\(s, x\) \(Go 1\.21\)$`
		if v == x {
			return i
		}
	}
	return -1
}

func reversed(s []string, x string) int {
	for i, v := range s { // want `use slices\.Index\(s, x\)`
		if x == v {
			return i
		}
	}
	return -1
}

func indexed(s []string, x string) int {
	for i := range s { // want `use slices\.Index\(s, x\)`
		if s[i] == x {
			return i
		}
	}
	return -1
}

func parenthesised(s []string, x string) int {
	for i, v := range s { // want `use slices\.Index\(s, x\)`
		if (v) == (x) {
			return i
		}
	}
	return -1
}

func threeClause(s []string, x string) int {
	for i := 0; i < len(s); i++ { // want `use slices\.Index\(s, x\)`
		if s[i] == x {
			return i
		}
	}
	return -1
}

func (r *Registry) fieldSlice(x string) int {
	for i, v := range r.names { // want `use slices\.Index\(r\.names, x\)`
		if v == x {
			return i
		}
	}
	return -1
}

func literalNeedle(s []string, ns []int) (int, int) {
	var a, b int
	a = func() int {
		for i, v := range s { // want `use slices\.Index\(s, "go"\)`
			if v == "go" {
				return i
			}
		}
		return -1
	}()
	b = func() int {
		for i, v := range ns { // want `use slices\.Index\(ns, 42\)`
			if v == 42 {
				return i
			}
		}
		return (-1)
	}()
	return a, b
}

// Floats are fine: slices.Index compares with ==, so NaN never matches in
// either form.
func floats(fs []float64, f float64) int {
	for i, v := range fs { // want `use slices\.Index\(fs, f\)`
		if v == f {
			return i
		}
	}
	return -1
}

func comparableStructs(s []item, x item) int {
	for i, v := range s { // want `use slices\.Index\(s, x\)`
		if v == x {
			return i
		}
	}
	return -1
}

func interfaces(s []any, x any, errs []error) int {
	for i, v := range s { // want `use slices\.Index\(s, x\)`
		if v == x {
			return i
		}
	}
	return -1
}

func nested(s []string, x string, ok bool) int {
	if ok {
		for i, v := range s { // want `use slices\.Index\(s, x\)`
			if v == x {
				return i
			}
		}
		return -1
	}
	switch {
	case !ok:
		for i, v := range s { // want `use slices\.Index\(s, x\)`
			if v == x {
				return i
			}
		}
		return -1
	}
	return 0
}

func predicates(items []item, names []string, ns []int, id int, prefix string) (int, int, int, int, int) {
	var a, b, c, d, e int
	a = func() int {
		for i, v := range items { // want `^loop returns the index of the first element of items that matches, or -1; use slices\.IndexFunc\(items, <predicate>\) \(Go 1\.21\)$`
			if v.ID == id {
				return i
			}
		}
		return -1
	}()
	b = func() int {
		for i := range items { // want `use slices\.IndexFunc\(items, <predicate>\)`
			if items[i].Name == prefix && items[i].ID > id {
				return i
			}
		}
		return -1
	}()
	c = func() int {
		for i, v := range names { // want `use slices\.IndexFunc\(names, <predicate>\)`
			if strings.HasPrefix(v, prefix) {
				return i
			}
		}
		return -1
	}()
	d = func() int {
		for i, v := range ns { // want `use slices\.IndexFunc\(ns, <predicate>\)`
			if v > 3 {
				return i
			}
		}
		return -1
	}()
	e = func() int {
		for i, v := range names { // want `use slices\.IndexFunc\(names, <predicate>\)`
			if isShort(v) {
				return i
			}
		}
		return -1
	}()
	return a, b, c, d, e
}

// The needle is not slices.Index material when its type differs from the
// element type, when it is evaluated per element (a call), or when the
// element type is not comparable: the predicate form still applies.
func predicateFallbacks(anys []any, x string, strs []string, funcs []func(), maps []map[string]int) (int, int, int, int) {
	var a, b, c, d int
	a = func() int {
		for i, v := range anys { // want `use slices\.IndexFunc\(anys, <predicate>\)`
			if v == x {
				return i
			}
		}
		return -1
	}()
	b = func() int {
		for i, v := range strs { // want `use slices\.IndexFunc\(strs, <predicate>\)`
			if v == next() {
				return i
			}
		}
		return -1
	}()
	c = func() int {
		for i, v := range funcs { // want `use slices\.IndexFunc\(funcs, <predicate>\)`
			if v == nil {
				return i
			}
		}
		return -1
	}()
	d = func() int {
		for i, v := range maps { // want `use slices\.IndexFunc\(maps, <predicate>\)`
			if v == nil {
				return i
			}
		}
		return -1
	}()
	return a, b, c, d
}

type counter struct{ n int }

func (c *counter) bump() bool { c.n++; return c.n > 2 }

func (c counter) big() bool { return c.n > 2 }

// A method call with a pointer receiver on a value-form element mutates the
// loop's copy in the loop and the predicate's copy in slices.IndexFunc alike.
func valueFormPointerMethod(cs []counter) int {
	for i, v := range cs { // want `use slices\.IndexFunc\(cs, <predicate>\)`
		if v.bump() {
			return i
		}
	}
	return -1
}

func valueFormPointerElements(cs []*counter) int {
	for i := range cs { // want `use slices\.IndexFunc\(cs, <predicate>\)`
		if cs[i].bump() {
			return i
		}
	}
	return -1
}

func indexFormValueMethod(cs []counter) int {
	for i := range cs { // want `use slices\.IndexFunc\(cs, <predicate>\)`
		if cs[i].big() {
			return i
		}
	}
	return -1
}

type holder struct{ p *counter }

// A pointer method on a value that is not part of the element mutates the
// same variable in the loop and in the predicate.
func pointerMethodOutsideElement(cs []counter, local counter, hs []holder) (int, int) {
	var a, b int
	a = func() int {
		for i := range cs { // want `use slices\.IndexFunc\(cs, <predicate>\)`
			if cs[i].n > 0 && local.bump() {
				return i
			}
		}
		return -1
	}()
	b = func() int {
		for i := range hs { // want `use slices\.IndexFunc\(hs, <predicate>\)`
			if hs[i].p.bump() {
				return i
			}
		}
		return -1
	}()
	return a, b
}

func parenthesisedElement(s []string, x string) int {
	for i := range s { // want `use slices\.Index\(s, x\)`
		if (s[i]) == x {
			return i
		}
	}
	return -1
}

type task struct {
	done func() bool
	g    *group
}

// A func field is not a method, and a pointer method on a value reached
// through a pointer field mutates the shared value in both forms.
func callsThroughFields(ts []task) (int, int) {
	var a, b int
	a = func() int {
		for i := range ts { // want `use slices\.IndexFunc\(ts, <predicate>\)`
			if ts[i].done() {
				return i
			}
		}
		return -1
	}()
	b = func() int {
		for i := range ts { // want `use slices\.IndexFunc\(ts, <predicate>\)`
			if ts[i].g.inner.bump() {
				return i
			}
		}
		return -1
	}()
	return a, b
}

// The element on both sides of == is no needle: v is out of scope at the call.
func elementBothSides(s []int) int {
	for i, v := range s { // want `use slices.IndexFunc\(s, <predicate>\)`
		if s[i] == v {
			return i
		}
	}
	return -1
}

// The element compared with itself is no needle.
func selfCompare(s []int) int {
	for i, v := range s { // want `use slices.IndexFunc\(s, <predicate>\)`
		if v == v {
			return i
		}
	}
	return -1
}

// Slicing a copy of the element (the value variable) or an element reached
// through a pointer changes nothing the predicate does not also change.
func slicedCopy(s [][4]byte, ps []*[4]byte) (int, int) {
	a := func() int {
		for i, v := range s { // want `use slices.IndexFunc\(s, <predicate>\)`
			if fill(v[:]) {
				return i
			}
		}
		return -1
	}()
	b := func() int {
		for i := range ps { // want `use slices.IndexFunc\(ps, <predicate>\)`
			if fill(ps[i][:]) {
				return i
			}
		}
		return -1
	}()
	return a, b
}

// A pointer method on a pointer element takes no address of the element: the
// loop and the predicate mutate the same pointee.
func pointerElements(cs []*counter) int {
	for i := range cs { // want `use slices.IndexFunc\(cs, <predicate>\)`
		if cs[i].bump() {
			return i
		}
	}
	return -1
}

// A pointer method on another slice's element takes no address of s[i].
func otherSliceMethod(cs, others []counter, x int) int {
	for i := range cs { // want `use slices.IndexFunc\(cs, <predicate>\)`
		if cs[i].n == x && others[0].bump() {
			return i
		}
	}
	return -1
}

func match(int) bool { return true }

func ready() bool { return true }

// A call whose arguments contain the read evaluates them first, and a call
// after the last read cannot change what was read.
func callAroundRead(s []int, cs []counter) (int, int, int) {
	var a, b, c int
	a = func() int {
		for i := range s { // want `use slices\.IndexFunc\(s, <predicate>\)`
			if match(s[i]) {
				return i
			}
		}
		return -1
	}()
	b = func() int {
		for i := range cs { // want `use slices\.IndexFunc\(cs, <predicate>\)`
			if cs[i].n > 1 && ready() {
				return i
			}
		}
		return -1
	}()
	c = func() int {
		for i := range s { // want `use slices\.IndexFunc\(s, <predicate>\)`
			if len(s) > 0 && s[i] > int(1) {
				return i
			}
		}
		return -1
	}()
	return a, b, c
}

// A read on the left of && or || is sequenced before a call on the right.
func readLeftOfLogical(s []int) (int, int, int) {
	var a, b, c int
	a = func() int {
		for i := range s { // want `use slices\.IndexFunc\(s, <predicate>\)`
			if s[i] > 0 && ready() {
				return i
			}
		}
		return -1
	}()
	b = func() int {
		for i := range s { // want `use slices\.IndexFunc\(s, <predicate>\)`
			if s[i] > 0 || ready() {
				return i
			}
		}
		return -1
	}()
	c = func() int {
		for i := range s { // want `use slices\.IndexFunc\(s, <predicate>\)`
			if (s[i] > 0 && s[i] < 9) || ready() {
				return i
			}
		}
		return -1
	}()
	return a, b, c
}
