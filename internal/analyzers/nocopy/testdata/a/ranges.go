package a

import (
	"bytes"
	"strings"
)

// A range value variable over a slice, array or map of a hazard type.

func ranges(bufs []bytes.Buffer, m map[string]bytes.Buffer) int {
	n := 0
	var arr [2]strings.Builder
	for _, b := range bufs { // want `^b copies a bytes.Buffer,`
		n += b.Len()
	}
	for _, sb := range arr { // want `^sb copies a strings.Builder,`
		n += sb.Len()
	}
	var v bytes.Buffer
	for _, v = range m { // want `^v copies a bytes.Buffer,`
		n += v.Len()
	}
	return n
}

// Ranging by index, discarding the value, or over pointers, a channel or a
// function copies no existing value of a hazard type here: a range function
// copies when it calls yield.

func notRanges(bufs []bytes.Buffer, ptrs []*bytes.Buffer, ch chan bytes.Buffer, seq func(func(int, bytes.Buffer) bool)) int {
	n := 0
	for i := range bufs {
		n += bufs[i].Len()
	}
	for i, _ := range bufs {
		n += bufs[i].Len()
	}
	for _, _ = range bufs {
		n++
	}
	for _, p := range ptrs {
		n += p.Len()
	}
	for b := range ch {
		n += b.Len()
	}
	for _, b := range seq {
		n += b.Len()
	}
	return n
}
