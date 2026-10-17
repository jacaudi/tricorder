package a

import (
	"bufio"
	"bytes"
)

// A function or method parameter, or a value receiver, declared with a hazard
// type.

type logBuf struct {
	buf bytes.Buffer
}

func (l logBuf) String() string { return l.buf.String() } // want `^l copies a logBuf,`

func (logBuf) Unnamed() {} // want `^logBuf copies a logBuf,`

func (l *logBuf) Write(p []byte) (int, error) { return l.buf.Write(p) }

func pair(a, b bufio.Reader) {} // want `^a copies a bufio.Reader,` `^b copies a bufio.Reader,`

func unnamed(bytes.Buffer) {} // want `^bytes.Buffer copies a bytes.Buffer,`

var literal = func(l logBuf) string { return l.buf.String() } // want `^l copies a logBuf,`

// Pointer parameters and receivers, variadic hazard parameters (the slice is
// the parameter) and results are not reported.

func fine(b *bytes.Buffer, l *logBuf, rest ...bytes.Buffer) bytes.Buffer {
	return bytes.Buffer{}
}
