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

// So is one over a type parameter whose type terms are all slices, arrays or
// maps.

func eachSlice[S ~[]bytes.Buffer](s S) int {
	n := 0
	for _, b := range s { // want `^b copies a bytes.Buffer,`
		n += b.Len()
	}
	return n
}

func eachExact[S []bytes.Buffer](s S) int {
	n := 0
	for _, b := range s { // want `^b copies a bytes.Buffer,`
		n += b.Len()
	}
	return n
}

func eachMap[M interface {
	~map[string]strings.Builder
	Len() int
}](m M) int {
	n := 0
	for _, sb := range m { // want `^sb copies a strings.Builder,`
		n += sb.Len()
	}
	return n
}

// A type parameter whose term is a range function copies when it calls
// yield, as below.

func eachSeq[F ~func(func(int, bytes.Buffer) bool)](seq F) int {
	n := 0
	for _, b := range seq {
		n += b.Len()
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
