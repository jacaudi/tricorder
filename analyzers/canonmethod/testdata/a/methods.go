package a

import "context"

// Exported is exported, so an external test package may implement it.
type Exported interface {
	Flush(ctx context.Context) error // want `^Flush has a canonical method name but signature func\(ctx context\.Context\) error; use the signature func\(\) error or another name \(Effective Go: interface names\)$`
}

type buf struct{ data []byte }

// Read: canonical forms are not reported, whatever the names.
func (b *buf) Read(p []byte) (int, error) { return copy(p, b.data), nil }

type named struct{}

func (named) Read(buf []byte) (n int, err error) { return 0, nil }

func (named) Write(_ []byte) (int, error) { return 0, nil }

// An alias for []byte is []byte.
type Bytes = []byte

type aliased struct{}

func (aliased) Read(p Bytes) (int, error) { return 0, nil }

// Read: every other signature is reported, on the name.
type reader struct{}

func (reader) Read() []byte { return nil } // want `^Read has a canonical method name but signature func\(\) \[\]byte; use the signature func\(\[\]byte\) \(int, error\) or another name \(Effective Go: interface names\)$`

func (reader) Write(s string) {} // want `^Write has a canonical method name but signature func\(s string\); use the signature func\(\[\]byte\) \(int, error\) or another name \(Effective Go: interface names\)$`

// Write: a variadic parameter is a different signature, and so is a defined
// slice type.
type writer struct{}

func (writer) Write(p ...byte) (int, error) { return 0, nil } // want `^Write has a canonical method name but signature func\(p \.\.\.byte\) \(int, error\); use the signature func\(\[\]byte\) \(int, error\) or another name \(Effective Go: interface names\)$`

type Chunk []byte

func (writer) Read(p Chunk) (int, error) { return 0, nil } // want `^Read has a canonical method name but signature func\(p Chunk\) \(int, error\); use the signature func\(\[\]byte\) \(int, error\) or another name \(Effective Go: interface names\)$`

func (writer) Flush(p []byte) (int, error) { return 0, nil } // want `^Flush has a canonical method name but signature func\(p \[\]byte\) \(int, error\); use the signature func\(\) error or another name \(Effective Go: interface names\)$`

// A different result type or count is another signature.
type counter struct{}

func (counter) Write(p []byte) int { return 0 } // want `^Write has a canonical method name but signature func\(p \[\]byte\) int; use the signature func\(\[\]byte\) \(int, error\) or another name \(Effective Go: interface names\)$`

func (counter) Read(p []byte) (int64, error) { return 0, nil } // want `^Read has a canonical method name but signature func\(p \[\]byte\) \(int64, error\); use the signature func\(\[\]byte\) \(int, error\) or another name \(Effective Go: interface names\)$`

// Close and Flush.
type closer struct{}

func (closer) Close() error { return nil }

func (closer) Flush() (err error) { return nil }

type std struct{}

func (std) Close() {} // want `^Close has a canonical method name but signature func\(\); use the signature func\(\) error or another name \(Effective Go: interface names\)$`

func (std) Flush() int { return 0 } // want `^Flush has a canonical method name but signature func\(\) int; use the signature func\(\) error or another name \(Effective Go: interface names\)$`

// A defined error type is not error.
type myErr struct{}

func (myErr) Error() string { return "" }

type typed struct{}

func (typed) Close() *myErr { return nil } // want `^Close has a canonical method name but signature func\(\) \*myErr; use the signature func\(\) error or another name \(Effective Go: interface names\)$`

// String.
type stringer struct{}

func (stringer) String() string { return "" }

type named2 struct{}

func (named2) String() (s string) { return "" }

type indent struct{}

func (indent) String(n int) string { return "" } // want `^String has a canonical method name but signature func\(n int\) string; use the signature func\(\) string or another name \(Effective Go: interface names\)$`

func (indent) Close() (int, error) { return 0, nil } // want `^Close has a canonical method name but signature func\(\) \(int, error\); use the signature func\(\) error or another name \(Effective Go: interface names\)$`

type bytesOut struct{}

func (bytesOut) String() []byte { return nil } // want `^String has a canonical method name but signature func\(\) \[\]byte; use the signature func\(\) string or another name \(Effective Go: interface names\)$`

// ToString is reported whatever its signature, with String's as the one to use.
type temp float64

func (temp) ToString() string { return "" } // want `^ToString has a canonical method name but signature func\(\) string; use the signature String\(\) string or another name \(Effective Go: interface names\)$`

func (temp) ToString2() string { return "" }

type tempArg struct{}

func (tempArg) ToString(n int) string { return "" } // want `^ToString has a canonical method name but signature func\(n int\) string; use the signature String\(\) string or another name \(Effective Go: interface names\)$`

// Names are matched exactly: case, prefix and suffix matter.
type other struct{}

func (other) read() []byte { return nil }

func (other) Reader() int { return 0 }

func (other) Closer(n int) {}

func (other) string() int { return 0 }

func (other) tostring() int { return 0 }

func (other) Tostring() int { return 0 }

func (other) WriteTo(n int) {}

// A function is not a method, and neither is a function-typed field or literal.
func Write(s string) {}

func String(n int) string { return "" }

func ToString() string { return "" }

type fielded struct {
	Close func(n int)
	Read  func() []byte
}

var literal = func(s string) { _ = s }

func use() {
	var f fielded
	f.Close = func(n int) {}
	_ = literal
}
