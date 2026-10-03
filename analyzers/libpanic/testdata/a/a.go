package a

import (
	"errors"
	"regexp"
	"strconv"
)

func Parse(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err) // want `panic in library code; return an error, or move it into a Must\* function`
	}
	return n
}

func MustParse(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

func mustCompile(s string) *regexp.Regexp {
	re, err := regexp.Compile(s)
	if err != nil {
		panic(err)
	}
	return re
}

func Must2(err error) {
	if err != nil {
		panic(err)
	}
}

func Mustard() {
	panic("not a Must function") // want `panic in library code`
}

func Compile(s string) (n int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = errors.New("compile failed")
		}
	}()
	if s == "" {
		panic("empty")
	}
	return len(s), nil
}

func helper(s string) int {
	if s == "" {
		panic("empty") // want `panic in library code`
	}
	return len(s)
}

func Guard(f func()) {
	defer func() {
		if r := recover(); r != nil {
			panic(r)
		}
	}()
	f()
}

func init() {
	if _, err := strconv.Atoi("1"); err != nil {
		panic(err)
	}
}

var pattern = func() *regexp.Regexp {
	re, err := regexp.Compile("a+")
	if err != nil {
		panic(err) // want `panic in library code`
	}
	return re
}()

var compiled = regexp.MustCompile("b+")

var lazy = func() int {
	panic("called later") // want `panic in library code`
}

func unreachable(n int) int {
	switch n {
	case 0:
		return 0
	default:
		panic("unreachable") // want `panic in library code`
	}
}

type T struct{}

func (T) MustGet() int { panic("method Must is exempt") }

// A package-level literal that recovers its own panic is exempt, with no
// function declaration around it.
var guarded = func(f func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = errors.New("recovered")
		}
	}()
	if f == nil {
		panic("nil func")
	}
	f()
	return nil
}

// The walk passes through a literal that does not recover to the declaration
// that does.
func Outer() (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = errors.New("recovered")
		}
	}()
	func() {
		panic("inner")
	}()
	return nil
}

// A recover in a sibling literal is not in any function around the panic.
var siblings = []func(){
	func() { _ = recover() },
	func() { panic("no recover around this one") }, // want `panic in library code`
}

func shadowedRecover() {
	recover := func() any { return nil }
	_ = recover()
	panic("recover is a local func here") // want `panic in library code`
}

func shadowedPanic() {
	panic := func(string) {}
	panic("a local func, not the builtin")
}

func parenthesised() {
	(panic)("still the builtin") // want `panic in library code`
}

func parenthesisedRecover() {
	defer func() { _ = (recover)() }()
	panic("recovered above")
}

// A method named init is not the package's init function.
func (T) init() {
	panic("a method, not init()") // want `panic in library code`
}
