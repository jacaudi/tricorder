package a

import (
	"bufio"
	"bytes"
	"hash/maphash"
	"strings"
	"sync"
)

// Every hazard type, copied by := from an identifier.

func each(buf bytes.Buffer, br bytes.Reader, sb strings.Builder, sr strings.Reader, r bufio.Reader, w bufio.Writer, sc bufio.Scanner, h maphash.Hash) { // want `buf copies a bytes.Buffer` `br copies a bytes.Reader` `sb copies a strings.Builder` `sr copies a strings.Reader` `r copies a bufio.Reader` `w copies a bufio.Writer` `sc copies a bufio.Scanner` `h copies a hash/maphash.Hash`
	_ = buf // want `^buf copies a bytes.Buffer, whose methods use a pointer receiver; the copy shares or corrupts its buffer \(a copied strings.Builder panics on use\); use a pointer \(Go code review comments: copying\)$`
	_ = br  // want `br copies a bytes.Reader`
	_ = sb  // want `sb copies a strings.Builder`
	_ = sr  // want `sr copies a strings.Reader`
	_ = r   // want `r copies a bufio.Reader`
	_ = w   // want `w copies a bufio.Writer`
	_ = sc  // want `sc copies a bufio.Scanner`
	_ = h   // want `h copies a hash/maphash.Hash`
}

// The right-hand side of =, := or a var initializer, when it is an
// identifier, a selector, an index expression or a dereference.

type holder struct {
	buf  bytes.Buffer
	bufs []bytes.Buffer
	byID map[string]bytes.Buffer
}

var global bytes.Buffer

var copied = global // want `^global copies a bytes.Buffer,`

func forms(b *bytes.Buffer, h *holder, k string) {
	c := *b // want `^\*b copies a bytes.Buffer,`
	d := h.buf // want `^h.buf copies a bytes.Buffer,`
	e := h.bufs[0] // want `^h.bufs\[0\] copies a bytes.Buffer,`
	var f = h.byID[k] // want `^h.byID\[k\] copies a bytes.Buffer,`
	g, ok := h.byID[k] // want `^h.byID\[k\] copies a bytes.Buffer,`
	c = d // want `^d copies a bytes.Buffer,`
	e, f = (f), *b // want `^f copies a bytes.Buffer,` `^\*b copies a bytes.Buffer,`
	_, _, _, _, _ = &c, &e, &f, &g, ok
}

// A struct or array holding a hazard type by value is one too, recursively.

type wrapper struct {
	name  string
	inner holder
}

type ring [4]strings.Builder

func nested(w *wrapper, r *ring) {
	x := *w // want `^\*w copies a wrapper,`
	y := *r // want `^\*r copies a ring,`
	z := w.inner // want `^w.inner copies a holder,`
	_, _, _ = &x, &y, &z
}

// An alias is the type it names, and the message prints that type.

type aliasBuf = bytes.Buffer

func aliased(b *aliasBuf) {
	c := *b // want `^\*b copies a bytes.Buffer,`
	_ = &c
}

// An embedded sync.Locker interface gives the value Lock and Unlock too, so
// copylocks does not cover the struct: it is reported.

type lockerBuf struct {
	sync.Locker
	buf bytes.Buffer
}

func lockerHeld(l *lockerBuf) {
	c := *l // want `^\*l copies a lockerBuf,`
	_ = &c
}
