package a

import (
	"bytes"
	"fmt"
	"strings"
)

// Such an expression passed as an argument to a value parameter.

func consume(b bytes.Buffer) int { return b.Len() } // want `^b copies a bytes.Buffer,`

func consumeAll(bs ...strings.Builder) int { return len(bs) }

type sink struct{}

func (sink) take(n int, b bytes.Buffer) {} // want `^b copies a bytes.Buffer,`

func generic[T any](v T) T { return v }

func args(b *bytes.Buffer, h *holder, s sink, sb *strings.Builder) {
	_ = consume(*b) // want `^\*b copies a bytes.Buffer,`
	s.take(1, h.buf) // want `^h.buf copies a bytes.Buffer,`
	_ = consumeAll(*sb, *sb) // want `^\*sb copies a strings.Builder,` `^\*sb copies a strings.Builder,`
	h.bufs = append(h.bufs, *b) // want `^\*b copies a bytes.Buffer,`
	_ = generic(h.buf) // want `^h.buf copies a bytes.Buffer,`
}

// Interface parameters, pointers, call results, composite literals and a
// spread slice are not value parameters taking an existing value.

func notArgs(b *bytes.Buffer, h *holder) {
	fmt.Println(*b)
	_ = consume(bytes.Buffer{})
	_ = consume(fresh())
	_ = consumeAll(make([]strings.Builder, 2)...)
	_ = consumeAll([]strings.Builder{}...)
	_ = len(h.bufs)
	_ = new(bytes.Buffer)
	_ = bytes.Buffer(*b)
	usePtr(&h.buf)
}

// The same copy into an interface is reported when assigned (plan ruling 18
// misses only the interface parameter above).
func intoInterface(b *bytes.Buffer) any {
	var a any = *b // want `^\*b copies a bytes.Buffer,`
	return a
}

func fresh() bytes.Buffer { return bytes.Buffer{} }

func usePtr(*bytes.Buffer) {}
