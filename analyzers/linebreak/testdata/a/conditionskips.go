package a

import (
	"errors"
	"slices"
)

type pair struct{ a, b int }

func conditionSkips(a, b int, p pair, xs []int) error {
	if a > 0 && b > 0 {
		return nil
	}
	// A break inside a composite literal is the literal's, not the condition's.
	if p != (pair{
		a: 1,
		b: 2,
	}) {
		return nil
	}
	if slices.Equal(xs, []int{
		1,
		2,
	}) {
		return nil
	}
	if p == (pair{
		a: 1,
	}) && a > 0 {
		return nil
	}
	// A break inside a function literal is the literal's.
	if func() bool {
		return a > b
	}() {
		return nil
	}
	if err := run(func() error {
		return errors.New("x")
	}); err != nil {
		return err
	}
	for _, v := range []int{
		1,
		2,
	} {
		_ = v
	}
	for i := 0; i < len([]int{
		1,
		2,
	}); i++ {
	}
	switch (pair{
		a: 1,
	}) {
	}
	// A string literal that spans lines is one token.
	if s := "x"; s == `a
b` {
		return nil
	}
	// A break inside a call's arguments is the call's, as at a call site.
	if slices.Equal(xs,
		[]int{1}) {
		return nil
	}
	for _, v := range slices.Repeat([]int{1},
		2) {
		_ = v
	}
	// A break inside an interface or struct type literal is the literal's.
	var v any = p
	if _, ok := v.(interface {
		M()
	}); ok {
		return nil
	}
	if s, ok := v.(struct {
		A int
	}); ok && s.A > 0 {
		return nil
	}
	// The body may span lines freely.
	if a > 0 {
		b++
		a++
	}
	for a < 3 {
		a++
	}
	for {
		break
	}
	switch {
	case a > 0:
	}
	select {}
}

func run(f func() error) error { return f() }
