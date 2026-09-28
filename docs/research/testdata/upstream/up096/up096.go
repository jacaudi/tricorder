// Package up096 shows escaped strings that should be raw strings.
package up096

// Quoted is text with quotes.
const Quoted = "say \"hello\"" // UP-96: escaped quotes instead of raw string

// Path is a Windows path.
const Path = "C:\\temp\\file" // UP-96: escaped backslashes instead of raw string

// Usage is multi-line help text.
const Usage = "usage: tool\n" + // UP-96: multi-line constant via \n concatenation
	"  -h help\n"
