package a

import (
	"bytes"
	"fmt"
	"io"
)

type named []byte

type buffer struct{ data []byte }

// Concrete functions and methods: the compiler zero-copies a conversion that
// does not escape. fmt.Println boxes its operand, a known miss.
func concrete(buf *bytes.Buffer, b []byte, dst []byte, n int) []byte {
	for range n {
		buf.Write([]byte("buffer"))
		if bytes.Equal(b, []byte("equal")) {
			continue
		}
		dst = append(dst, []byte("spread")...)
		fmt.Println([]byte("boxed"))
	}
	return dst
}

// A return runs once per call, not once per iteration.
func returned(n int) []byte {
	for i := range n {
		if i > 2 {
			return []byte("ret")
		}
	}
	return nil
}

func returnedCall(w io.Writer, n int) (int, error) {
	for i := range n {
		if i > 1 {
			return w.Write([]byte("ret call"))
		}
	}
	return 0, nil
}

// Outside a loop, or in a function literal the loop only creates.
func notLooped(w io.Writer, n int) {
	w.Write([]byte("once"))
	for range n {
		go func() { w.Write([]byte("goroutine")) }()
		defer func() { w.Write([]byte("deferred")) }()
	}
}

// The loop's header is not its body.
func loopHeader(w io.Writer, n int) {
	for i := 0; i < n; w.Write([]byte("post")) {
		i++
	}
	for range [][]byte{[]byte("range")} {
	}
}

// Not a []byte conversion of a constant string.
func notConst(w io.Writer, s string, n int) {
	for range n {
		w.Write([]byte(s))
		w.Write(named("named"))
		w.Write([]byte(string([]rune("runes"))))
	}
}

// A field, or an array element's field, of a value declared in the body,
// reached without a dereference: the struct or array is made again on every
// iteration on the stack (go1.27.2 go build -gcflags=-m: does not escape).
func loopLocalValue(n int) (c int) {
	for range n {
		var s sink
		s.last = []byte("field")
		var a [1]sink
		a[0].last = []byte("array")
		c += len(s.last) + len(a[0].last)
	}
	return c
}

// Variables declared in the body, the blank identifier, composite literals,
// builtins other than append, append's first argument, and a call through a
// function value no variable holds.
func local(get func() func([]byte), n int) (c int) {
	for range n {
		b := []byte("define")
		var v = []byte("var")
		var w []byte
		w = []byte("assign")
		_ = []byte("blank")
		x := buffer{data: []byte("literal")}
		c += copy(b, []byte("copy")) + len(v) + len(w) + len(x.data)
		b = append([]byte("first"), 'x')
		get()([]byte("result"))
	}
	return c
}
