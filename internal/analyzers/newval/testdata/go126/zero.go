package a

import (
	"encoding/json"
	"sync"
)

type names []string

// --- Form 2: var x T used only as &x is new(T) (Google style: declaring
// variables with zero values). A zero value evaluates nothing, so it is
// reported at any distance. The Go 1.26 gate does not apply: new(T) has always
// compiled. ---

func start(*sync.WaitGroup) {}

func zeroStruct() *point {
	var p point
	return &p // want `^p is declared only to take its address; use new\(point\) \(Google style: declaring variables with zero values\)$`
}

func zeroAtDistance() *point {
	var p point
	mutate()
	return &p // want `^p is declared only to take its address; use new\(point\) \(Google style`
}

func zeroQualified() {
	var wg sync.WaitGroup
	start(&wg) // want `^wg is declared only to take its address; use new\(sync\.WaitGroup\) \(Google style`
}

// A type parameter's underlying type is its constraint, so new(S) is not
// initstyle's new-of-a-slice report.
func zeroSliceTypeParam[S ~[]int]() *S {
	var s S
	return &s // want `^s is declared only to take its address; use new\(S\) \(Google style`
}

func zeroInterface() *error {
	var e error
	return &e // want `^e is declared only to take its address; use new\(error\) \(Google style`
}

func zeroArray() *[limit]byte {
	var buf [limit]byte
	return &buf // want `^buf is declared only to take its address; use new\(\[limit\]byte\) \(Google style`
}

func zeroTypeParam[T any]() *T {
	var v T
	return &v // want `^v is declared only to take its address; use new\(T\) \(Google style`
}

func zeroInIf(ok bool) *point {
	var p point
	if ok {
		return &p // want `^p is declared only to take its address; use new\(point\) \(Google style`
	}
	return nil
}

// A long type is shown as ...
func zeroLongType() *struct{ aaaaaaaaaaaaaaaaaaaa, bbbbbbbbbbbbbbbbbbbb, cccccccccccccccccccc, dddddddddddd int } {
	var v struct{ aaaaaaaaaaaaaaaaaaaa, bbbbbbbbbbbbbbbbbbbb, cccccccccccccccccccc, dddddddddddd int }
	return &v // want `^v is declared only to take its address; use new\(\.\.\.\) \(Google style: declaring variables with zero values\)$`
}

// --- Form 2, not reported ---

// A slice, map or chan type: initstyle reports new(T) of one, and var x T with
// &x is the form it accepts, as in json.Unmarshal(b, &v) (commit bf2c1f0).

func zeroMapDecode(b []byte) error {
	var m map[string]any
	return json.Unmarshal(b, &m)
}

func zeroMapNew(b []byte) error {
	return json.Unmarshal(b, new(map[string]any))
}

func zeroSlice() *[]int {
	var s []int
	return &s
}

func zeroNamedSlice() *names {
	var s names
	return &s
}

func zeroChan() *chan int {
	var c chan int
	return &c
}

func zeroUsedTwice() *point {
	var p point
	p.x = 1
	return &p
}

func zeroLoop() []*point {
	var ps []*point
	var p point
	for range 3 {
		ps = append(ps, &p)
	}
	return ps
}

func zeroClosure() func() *point {
	var p point
	return func() *point { return &p }
}

func zeroShadowedNew() *point {
	new := 1
	_ = new
	var p point
	return &p
}

func zeroShadowedType() *point {
	var p point
	{
		point := 3
		_ = point
		return &p
	}
}

func zeroShadowedLength() *[limit]byte {
	var buf [limit]byte
	{
		const limit = 4
		_ = limit
		return &buf
	}
}

func zeroTwoNames() *point {
	var p, q point
	_ = q
	return &p
}

func zeroWithValue() *point {
	var p point = point{}
	return &p // want `use &point\{\}`
}

func zeroNeverAddressed() point {
	var p point
	return p
}
