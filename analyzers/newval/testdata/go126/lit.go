package a

import "fmt"

type point struct{ x, y int }

func keep(*point) {}

// --- Form 1: x := T{...} used only as &x is &T{...} (Effective Go: composite
// literals). The Go 1.26 gate does not apply: &T{...} has always compiled. ---

func literal() *point {
	p := point{1, 2}
	return &p // want `^p is declared only to take its address; use &point\{1, 2\} \(Effective Go: composite literals\)$`
}

func emptyLiteral() *point {
	p := point{}
	return &p // want `^p is declared only to take its address; use &point\{\} \(Effective Go: composite literals\)$`
}

func varLiteral() *point {
	var p = point{3, 4}
	return &p // want `^p is declared only to take its address; use &point\{3, 4\} \(Effective Go: composite literals\)$`
}

func varTypedLiteral() *point {
	var p point = point{5, 6}
	return &p // want `^p is declared only to take its address; use &point\{5, 6\} \(Effective Go: composite literals\)$`
}

func sliceElems() *[]int {
	s := []int{1, 2, 3}
	return &s // want `^s is declared only to take its address; use &\[\]int\{1, 2, 3\} \(Effective Go`
}

func mapLiteral() *map[string]int {
	m := map[string]int{"a": 1}
	return &m // want `^m is declared only to take its address; use &map\[string\]int\{"a": 1\} \(Effective Go`
}

func arrayLiteral() *[3]int {
	a := [...]int{1, 2, 3}
	return &a // want `^a is declared only to take its address; use &\[\.\.\.\]int\{1, 2, 3\} \(Effective Go`
}

func nestedLiteral() *[]point {
	ps := []point{{1, 2}, {3, 4}}
	return &ps // want `^ps is declared only to take its address; use &\[\]point\{\{1, 2\}, \{3, 4\}\} \(Effective Go`
}

func parenthesized() *point {
	p := (point{1, 2})
	return &p // want `^p is declared only to take its address; use &\(point\{1, 2\}\) \(Effective Go`
}

// A literal of constants has no evaluation order, so it is reported at any
// distance, like a constant for new.
func literalAtDistance() *point {
	p := point{limit, 2}
	mutate()
	return &p // want `^p is declared only to take its address; use &point\{limit, 2\} \(Effective Go`
}

func nestedConstantsAtDistance() *[]point {
	ps := []point{{1, 2}, {limit, 4}}
	mutate()
	return &ps // want `use &\[\]point\{\{1, 2\}, \{limit, 4\}\}`
}

// A literal of non-constant elements follows condition 6: &x in the next
// statement, with nothing that could be reordered.
func variableElements(n int) *point {
	p := point{n, 2}
	return &p // want `^p is declared only to take its address; use &point\{n, 2\} \(Effective Go`
}

func callElements() *point {
	p := point{compute(), 2}
	return &p // want `^p is declared only to take its address; use &point\{compute\(\), 2\} \(Effective Go`
}

func variableElementsGap(n int) *point {
	p := point{n, 2}
	mutate()
	return &p
}

func callElementsGap() *point {
	p := point{compute(), 2}
	mutate()
	return &p
}

func callElementsReordered(n int) {
	p := point{compute(), 2}
	use(n, &p)
}

// A literal inside a call argument is the same shape as the return.
func argument() {
	p := point{1, 2}
	keep(&p) // want `^p is declared only to take its address; use &point\{1, 2\} \(Effective Go`
}

// new is not used, so shadowing it changes nothing.
func shadowedNewLiteral() *point {
	new := 1
	_ = new
	p := point{1, 2}
	return &p // want `^p is declared only to take its address; use &point\{1, 2\} \(Effective Go`
}

// 80 characters are shown; 81 are not.
func longLiteral() *[]string {
	s := []string{"aaaaaaaaaaaaaaaaaaaa", "bbbbbbbbbbbbbbbbbbbb", "cccccccccccccccccccc", "dddddd"}
	return &s // want `^s is declared only to take its address; use &\.\.\. \(Effective Go: composite literals\)$`
}

// --- Form 1, not reported ---

func literalUsedTwice() *point {
	p := point{1, 2}
	_ = p.x
	return &p
}

func literalInLoop() []*point {
	var ps []*point
	p := point{1, 2}
	for range 3 {
		ps = append(ps, &p)
	}
	return ps
}

func literalInClosure() func() *point {
	p := point{1, 2}
	return func() *point { return &p }
}

func addressLiteral() **point {
	p := &point{1, 2}
	return &p
}

func literalToInterface() *fmt.Stringer {
	var s fmt.Stringer = sized(3)
	return &s
}

type sized int

func (s sized) String() string { return fmt.Sprint(int(s)) }

func literalSlicedToInterface() *any {
	var v any = point{1, 2}
	return &v
}

func literalShadowedType() *point {
	p := point{1, 2}
	{
		point := 3
		_ = point
		return &p
	}
}

func literalShadowedElement(n int) *point {
	p := point{n, 2}
	{
		n := 7
		_ = n
		return &p
	}
}
