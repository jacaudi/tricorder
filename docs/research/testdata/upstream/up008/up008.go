// Package up008 shows non-canonical method names and signatures.
package up008

import "strconv"

// Celsius is a temperature.
type Celsius float64

// ToString formats the temperature.
func (c Celsius) ToString() string { return strconv.FormatFloat(float64(c), 'f', 1, 64) } // UP-8: ToString instead of String

// Buffer is a fixture type.
type Buffer struct{ data []byte }

// String formats with indentation.
func (b *Buffer) String(indent int) string { return strconv.Itoa(indent) + string(b.data) } // UP-8: String non-canonical

// Read returns the data.
func (b *Buffer) Read() []byte { return b.data } // UP-8: Read non-canonical

// Write appends s.
func (b *Buffer) Write(s string) { b.data = append(b.data, s...) } // UP-8: Write non-canonical

// Close clears the buffer.
func (b *Buffer) Close() { b.data = nil } // UP-8: Close non-canonical

// Flush reports the length.
func (b *Buffer) Flush() int { return len(b.data) } // UP-8: Flush non-canonical
