package a

import "io"

const header = "header"

type sink struct {
	emit func([]byte)
	last []byte
	io.Writer
}

var (
	global  []byte
	publish func([]byte)
)

type raw = []byte

// An interface method: Uber's Bad example.
func ifaceWrite(w io.Writer, n int) {
	for range n {
		w.Write([]byte("Hello world")) // want `^\[\]byte\("Hello world"\) allocates a new slice on every iteration because it escapes; convert it once before the loop, and then every use shares one array, so no receiver may modify it \(Uber: avoid repeated string-to-byte conversions\)$`
	}
}

// A named constant, through parentheses, in a three-clause for, nested in an
// if.
func namedConst(w io.Writer, n int) error {
	for i := 0; i < n; i++ {
		if i > 0 {
			if _, err := w.Write(([]byte(header))); err != nil { // want `^\[\]byte\(header\) allocates a new slice on every iteration`
				return err
			}
		}
	}
	return nil
}

// A method expression of an interface, a method promoted from an embedded
// interface, and a method of a type parameter's constraint.
func ifaceForms[W io.Writer](s sink, w W, ws []io.Writer) {
	for _, x := range ws {
		io.Writer.Write(x, []byte("expr")) // want `^\[\]byte\("expr"\) allocates`
		s.Write([]byte("promoted"))        // want `^\[\]byte\("promoted"\) allocates`
		w.Write([]byte("typeparam"))       // want `^\[\]byte\("typeparam"\) allocates`
	}
}

// Func-typed parameters, locals, fields and package-level variables.
func funcValues(f func([]byte), s *sink, n int) {
	g := func(b []byte) { _ = b }
	for range n {
		f([]byte("param"))        // want `^\[\]byte\("param"\) allocates`
		g([]byte("local"))        // want `^\[\]byte\("local"\) allocates`
		s.emit([]byte("field"))   // want `^\[\]byte\("field"\) allocates`
		publish([]byte("global")) // want `^\[\]byte\("global"\) allocates`
	}
}

// Stores: a field, a package-level variable, map and slice elements, a
// variable declared before the loop, and a range variable, which the compiler
// also places outside the loop body.
func stores(s *sink, m map[int][]byte, xs [][]byte, rows [][]byte) int {
	var last []byte
	for i := range xs {
		s.last = []byte("field")  // want `^\[\]byte\("field"\) allocates`
		global = []byte("global") // want `^\[\]byte\("global"\) allocates`
		m[i] = []byte("map")      // want `^\[\]byte\("map"\) allocates`
		xs[i] = []byte("slice")   // want `^\[\]byte\("slice"\) allocates`
		last = []byte("outer")    // want `^\[\]byte\("outer"\) allocates`
	}
	for _, row := range rows {
		row = []byte("range") // want `^\[\]byte\("range"\) allocates`
		_ = row
	}
	return len(last)
}

// An element of append, and a channel send.
func appendSend(out [][]byte, ch chan<- []byte, n int) [][]byte {
	for range n {
		out = append(out, []byte("a"), []byte("b")) // want `^\[\]byte\("a"\) allocates` `^\[\]byte\("b"\) allocates`
		ch <- []byte("sent")                        // want `^\[\]byte\("sent"\) allocates`
	}
	return out
}

// A loop inside a function literal counts for a conversion in that literal.
func inLiteral(w io.Writer, n int) func() {
	return func() {
		for range n {
			w.Write([]byte("literal")) // want `^\[\]byte\("literal"\) allocates`
		}
	}
}

// An alias of []byte is []byte; a long constant prints as an ellipsis.
func aliased(w io.Writer, n int) {
	for range n {
		w.Write(raw("alias"))                                                  // want `^\[\]byte\("alias"\) allocates`
		w.Write([]byte("a constant much longer than forty characters in all")) // want `^\[\]byte\(…\) allocates`
	}
}

// Map and slice element stores, and stores through a pointer, escape even
// when the map, slice or pointer is declared in the body (go1.27.2 go build
// -gcflags=-m: escapes to heap); so does a store into a call result.
func loopLocalContainer(get func() *sink, n int) (c int) {
	for range n {
		m := map[int][]byte{}
		m[0] = []byte("map") // want `^\[\]byte\("map"\) allocates`
		s := make([][]byte, 1)
		s[0] = []byte("slice") // want `^\[\]byte\("slice"\) allocates`
		p := &sink{}
		p.last = []byte("pointer")  // want `^\[\]byte\("pointer"\) allocates`
		get().last = []byte("call") // want `^\[\]byte\("call"\) allocates`
		c += len(m) + len(s) + len(p.last)
	}
	return c
}
