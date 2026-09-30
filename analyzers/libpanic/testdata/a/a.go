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
