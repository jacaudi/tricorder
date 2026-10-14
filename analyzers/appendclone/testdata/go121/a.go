package a

type T struct{ a int }

type S []int

type B []byte

func f() []int { return nil }

func id(s []int) []int { return s }

type holder struct{ items []T }

// Reported: the clip form, append(s[:0:0], s...).

func clip(s []int) []int {
	return append(s[:0:0], s...) // want `^append\(s\[:0:0\], s\.\.\.\) copies s; use slices\.Clone\(s\) \(Go 1\.21\)$`
}

func clipField(h holder) []T {
	return append(h.items[:0:0], h.items...) // want `^append\(h\.items\[:0:0\], h\.items\.\.\.\) copies h\.items; use slices\.Clone\(h\.items\) \(Go 1\.21\)$`
}

func clipIndex(m map[string][]int, k string) []int {
	return append(m[k][:0:0], m[k]...) // want `use slices\.Clone\(m\[k\]\) \(Go 1\.21\)$`
}

func clipNamed(s S) S {
	return append(s[:0:0], s...) // want `use slices\.Clone\(s\) \(Go 1\.21\)$`
}

func clipBytes(b []byte) []byte {
	return append(b[:0:0], b...) // want `^append\(b\[:0:0\], b\.\.\.\) copies b; use bytes\.Clone\(b\) \(Go 1\.21\)$`
}

func clipNamedBytes(b B) B {
	return append(b[:0:0], b...) // want `use slices\.Clone\(b\) \(Go 1\.21\)$`
}

func clipParen(s []int) []int {
	return append((s)[:0:0], (s)...) // want `^append\(s\[:0:0\], s\.\.\.\) copies s; use slices\.Clone\(s\) \(Go 1\.21\)$`
}

// Reported: the nil form, append([]T(nil), s...).

func nilConv(s []int) []int {
	return append([]int(nil), s...) // want `^append\(\[\]int\(nil\), s\.\.\.\) copies s; use slices\.Clone\(s\), which returns an empty non-nil slice where this returns nil for an empty non-nil s \(Go 1\.21\)$`
}

func nilConvCall() []int {
	return append([]int(nil), f()...) // want `copies f\(\); use slices\.Clone\(f\(\)\), which returns an empty non-nil slice where this returns nil for an empty non-nil f\(\) \(Go 1\.21\)$`
}

func nilConvStruct(s []T) []T {
	return append([]T(nil), s...) // want `use slices\.Clone\(s\), which returns`
}

func nilConvBytes(b []byte) []byte {
	return append([]byte(nil), b...) // want `^append\(\[\]byte\(nil\), b\.\.\.\) copies b; use bytes\.Clone\(b\), which returns an empty non-nil slice where this returns nil for an empty non-nil b \(Go 1\.21\)$`
}

func nilConvParen(s []int) []int {
	return append(([]int)(nil), s...) // want `^append\(\(\[\]int\)\(nil\), s\.\.\.\) copies s; use slices\.Clone\(s\), which returns`
}

// The printed conversion keeps its parentheses: []func()(nil) and *T(nil)
// would not type-check.
func nilConvParenFunc(fs []func()) []func() {
	return append(([]func())(nil), fs...) // want `^append\(\(\[\]func\(\)\)\(nil\), fs\.\.\.\) copies fs; use slices\.Clone\(fs\), which returns`
}

func nilConvParenPointer(ps []*T) []*T {
	return append(([]*T)(nil), ps...) // want `^append\(\(\[\]\*T\)\(nil\), ps\.\.\.\) copies ps; use slices\.Clone\(ps\), which returns`
}

func nilConvNamed(s S) S {
	return append(S(nil), s...) // want `^append\(S\(nil\), s\.\.\.\) copies s; use slices\.Clone\(s\), which returns`
}

func subSlice(s []int) []int {
	return append([]int(nil), s[1:]...) // want `use slices\.Clone\(s\[1:\]\), which returns`
}

// Not reported.

func emptyLiteral(s []int) []int {
	return append([]int{}, s...) // D137: non-nil for a nil s, often deliberate (JSON [])
}

func makeCopy(s []int) []int {
	return append(make([]int, 0, len(s)), s...) // D137: non-nil for a nil s
}

func growIdiom(n int) []byte {
	return append([]byte(nil), make([]byte, n)...) // an allocation idiom, not a copy
}

func sideEffect() []int {
	return append(f()[:0:0], f()...) // two calls: not effect-free
}

func differentSlices(a, b []int) []int {
	return append(a[:0:0], b...)
}

func twoElems(a, b int) []int {
	return append([]int(nil), a, b)
}

func noSpread(s []int, x int) []int {
	return append(s[:0:0], x)
}

func noSpreadAny(s []any) []any {
	return append(s[:0:0], s) // appends s as one element
}

func inPlace(s []int) []int {
	return append(s[:0], s...)
}

func lowBound(s []int) []int {
	return append(s[0:0:0], s...) // not the canonical s[:0:0]
}

func nonZeroHigh(s []int) []int {
	return append(s[:1:1], s...)
}

func nonZeroMax(s []int) []int {
	return append(s[:0:1], s...)
}

func namedConv(s S) []int {
	return append([]int(nil), s...) // the result type []int would become S
}

func fromString(str string) []byte {
	return append([]byte(nil), str...) // not a slice copy
}

func appendOnto(dst, src []int) []int {
	return append(dst, src...)
}

func nonNilConv(s []int, base []int) []int {
	return append([]int(base), s...) // the conversion of a value, not of nil
}

func callNotConv(s []int) []int {
	return append(id(nil), s...) // a call, not a conversion
}

func shadowed(s []int) []int {
	append := func(dst []int, src ...int) []int { return dst }
	return append(s[:0:0], s...)
}

// s[:n:0] compiles with a variable n but panics unless n is 0, where
// slices.Clone would not: not the clip form.
func variableHigh(s []int, n int) []int {
	return append(s[:n:0], s...)
}

const zero = 0

// s[:zero:zero] is not the literal clip form (D144).
func namedBounds(s []int) []int {
	return append(s[:zero:zero], s...)
}

// deref's message parenthesizes *p before slicing it.
func deref(p *[]int) []int {
	return append((*p)[:0:0], *p...) // want `^append\(\(\*p\)\[:0:0\], \*p\.\.\.\) copies \*p; use slices\.Clone\(\*p\) \(Go 1\.21\)$`
}
