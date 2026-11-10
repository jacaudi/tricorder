package a

import (
	"fmt"
	"io"
	"strings"
)

const size = 4

var counter int

// Package-level placeholders.

var _ = fmt.Printf // want `^var _ = fmt\.Printf is a placeholder that silences the compiler; use fmt\.Printf or delete it \(Effective Go: the blank identifier\)$`

var _ io.Reader // want `^var _ io\.Reader is a placeholder that silences the compiler; use io\.Reader or delete it \(Effective Go: the blank identifier\)$`

var (
	_ = (strings.ToUpper) // want `^var _ = strings\.ToUpper is a placeholder`
	_ = counter           // want `^var _ = counter is a placeholder`
	_ Handler             // want `^var _ Handler is a placeholder`
)

// A side effect, and array-length and index assertions.
var (
	_ = fmt.Sprint("init")
	_ [size - 4]struct{}
	_ = [1]struct{}{}[size-4]
)

// A local variable silenced in a function, a range variable included.
func silenced() {
	x := 1
	_ = x // want `^_ = x is a placeholder that silences the compiler; use x or delete it \(Effective Go: the blank identifier\)$`
	for i := range 3 {
		_ = (i) // want `^_ = i is a placeholder`
	}
	func() {
		y := x
		_ = y // want `^_ = y is a placeholder`
	}()
}

type service struct{ name string }

// Parameters, results and receivers are left unused on purpose; package-level
// variables, fields, constants, indexes, receives and calls are not locals;
// two blanks, and a var in a function, are not the shape.
func (s *service) kept(p int, xs []int, ch chan int) (r int) {
	_ = s
	_ = p
	_ = r
	_ = counter
	_ = s.name
	_ = size
	_ = xs[0]
	_ = <-ch
	_ = fmt.Sprint(p)
	a, b := 1, 2
	_, _ = a, b
	var _ = a
	var _ io.Writer
	return 0
}
