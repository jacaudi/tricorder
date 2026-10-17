package a

import (
	"bytes"
	"strings"
	"sync"
	"sync/atomic"
)

// return x, composite literals and call results are not reported.

func ret(b *bytes.Buffer) bytes.Buffer {
	return *b
}

func literals() {
	b := bytes.Buffer{}
	var sb strings.Builder
	h := holder{}
	w := wrapper{name: "x"}
	f := fresh()
	_, _, _, _, _ = &b, &sb, &h, &w, &f
}

// Types copylocks covers, those holding a sync.Locker or noCopy, are skipped.

type lockedBuf struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

type countedBuf struct {
	n   atomic.Int64
	buf bytes.Buffer
}

type waitBuf struct {
	wg  sync.WaitGroup
	buf strings.Builder
}

func covered(l *lockedBuf, c *countedBuf, w *waitBuf) {
	a := *l
	b := *c
	d := *w
	_, _, _ = &a, &b, &d
}

// Pointers and interfaces holding a hazard type are safe to copy.

type ptrHolder struct {
	buf *bytes.Buffer
}

func pointers(p *ptrHolder, s []*bytes.Buffer, r interface{ Len() int }) {
	q := *p
	t := s[0]
	u := r
	_, _, _ = q, t, u
}
