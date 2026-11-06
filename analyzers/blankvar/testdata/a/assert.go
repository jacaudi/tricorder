package a

import (
	"bytes"
	"errors"
	"fmt"
	"io"
)

// Assertions that build a value.

var _ fmt.Stringer = &Handler{} // want `^interface assertion builds a \*Handler value; use the zero value \(\*Handler\)\(nil\) \(Uber: verify interface compliance\)$`

var (
	_ fmt.Stringer = &Handler{Name: "h"} // want `^interface assertion builds a \*Handler value; use the zero value \(\*Handler\)\(nil\)`
	_ fmt.Stringer = new(Handler)        // want `^interface assertion builds a \*Handler value; use the zero value \(\*Handler\)\(nil\)`
	_ fmt.Stringer = &Box[int]{}         // want `^interface assertion builds a \*Box\[int\] value; use the zero value \(\*Box\[int\]\)\(nil\)`
	_ io.Reader    = bytes.NewReader(nil) // want `^interface assertion builds a \*bytes\.Reader value; use the zero value \(\*bytes\.Reader\)\(nil\)`
	_ Stringer     = &Handler{}          // want `^interface assertion builds a \*Handler value`
)

// Non-empty composite literals and calls, one per zero-value message.
var (
	_ fmt.Stringer = Value{Name: "v"}   // want `^interface assertion builds a Value value; use the zero value Value\{\}`
	_ fmt.Stringer = pair{1, 2}         // want `^interface assertion builds a pair value; use the zero value pair\{\}`
	_ fmt.Stringer = set{"a": true}     // want `^interface assertion builds a set value; use the zero value set\(nil\)`
	_ fmt.Stringer = list{1}            // want `^interface assertion builds a list value; use the zero value list\(nil\)`
	_ fmt.Stringer = makeFn()           // want `^interface assertion builds a fn value; use the zero value fn\(nil\)`
	_ fmt.Stringer = make(ch)           // want `^interface assertion builds a ch value; use the zero value ch\(nil\)`
	_ fmt.Stringer = defaultLevel()     // want `^interface assertion builds a level value; use the zero value level\(0\)`
	_ fmt.Stringer = parse("red")       // want `^interface assertion builds a color value; use the zero value color\(""\)`
	_ fmt.Stringer = (newFlag())        // want `^interface assertion builds a flag value; use the zero value flag\(false\)`
)

// An assertion in a function is reported too.
func local() {
	var _ fmt.Stringer = &Handler{} // want `^interface assertion builds a \*Handler value`
}

// Zero values, conversions, identifiers and calls returning an interface.
var (
	_ fmt.Stringer = (*Handler)(nil)
	_ fmt.Stringer = Value{}
	_ fmt.Stringer = pair{}
	_ fmt.Stringer = set(nil)
	_ fmt.Stringer = list(nil)
	_ fmt.Stringer = fn(nil)
	_ fmt.Stringer = ch(nil)
	_ fmt.Stringer = level(0)
	_ fmt.Stringer = color("")
	_ fmt.Stringer = flag(false)
	_ fmt.Stringer = level(2)
	_ fmt.Stringer = handler
	_ error        = errors.New("e")
	_ Handler      = Handler{Name: "not an interface"}
)

var handler = &Handler{}

var named fmt.Stringer = &Handler{}

// A type parameter is not an interface type, and its zero value is *new(T).
func generic[T interface {
	~struct{ Name string }
	fmt.Stringer
}]() {
	var _ T = T{Name: "t"}
	var _ T = zero[T]()
	var _ fmt.Stringer = T{Name: "t"} // want `^interface assertion builds a T value; use the zero value \*new\(T\)`
}
