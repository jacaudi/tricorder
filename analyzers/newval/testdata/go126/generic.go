package a

import "slices"

func g[T any](T) {}

// A generic function without explicit instantiation takes its type arguments
// from the declared type, so new(g) and new(slices.Sort) do not compile.
func genericFunc() *func(int) {
	var f func(int) = g
	return &f
}

func genericQualified() *func([]int) {
	var f func([]int) = slices.Sort
	return &f
}

// An explicit instantiation has a type of its own.
func instantiated() *func(int) {
	var f func(int) = g[int]
	return &f // want `^f is declared only to take its address; use new\(g\[int\]\) \(Go 1\.26\)$`
}

func g2[A, B any](A, B) {}

// A partial instantiation infers the rest from the declared type too:
// new(g2[int]) cannot infer B.
func partial() *func(int, string) {
	var f func(int, string) = g2[int]
	return &f
}

func fullList() *func(int, string) {
	var f func(int, string) = g2[int, string]
	return &f // want `^f is declared only to take its address; use new\(g2\[int, string\]\) \(Go 1\.26\)$`
}

// nil takes its type from the declaration: new(nil) does not compile.
func nilPointer() **int {
	var p *int = nil
	return &p
}
