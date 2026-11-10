package a

import "fmt"

// Types that satisfy fmt.Stringer, one per zero-value form.

type Handler struct{ Name string }

func (h *Handler) String() string { return h.Name }

type Value struct{ Name string }

func (v Value) String() string { return v.Name }

type Box[T any] struct{ v T }

func (b *Box[T]) String() string { return fmt.Sprint(b.v) }

type pair [2]int

func (p pair) String() string { return "pair" }

type set map[string]bool

func (s set) String() string { return "set" }

type list []int

func (l list) String() string { return "list" }

type fn func() string

func (f fn) String() string { return f() }

type ch chan int

func (c ch) String() string { return "ch" }

type level int

func (l level) String() string { return "level" }

type color string

func (c color) String() string { return string(c) }

type flag bool

func (f flag) String() string { return "flag" }

type Stringer = fmt.Stringer

func makeFn() fn         { return func() string { return "" } }
func defaultLevel() level { return 1 }
func parse(s string) color { return color(s) }
func newFlag() flag       { return true }
func zero[T any]() (t T)  { return t }
