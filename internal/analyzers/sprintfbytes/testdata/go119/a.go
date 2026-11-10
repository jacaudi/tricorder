package a

import (
	"fmt"
	"io"
)

type Bytes []byte

func forms(w io.Writer, name string, n int) ([]byte, []byte, []byte, Bytes) {
	buf := []byte("hdr:")
	buf = append(buf, []byte(fmt.Sprintf("name=%s", name))...) // want `appending fmt.Sprintf output builds a throwaway string; use fmt.Appendf\(buf, ...\) \(Go 1.19\)$`
	buf = append(buf, fmt.Sprint(n)...)                        // want `appending fmt.Sprint output builds a throwaway string; use fmt.Append\(buf, ...\) \(Go 1.19\)$`
	raw := []byte(fmt.Sprintf("n=%d", n))                      // want `\[\]byte\(fmt.Sprintf\(...\)\) builds a throwaway string; use fmt.Appendf\(nil, ...\), which returns nil, not an empty slice, when the output is empty \(Go 1.19\)$`
	w.Write([]byte(fmt.Sprintf("n=%d", n)))
	var named Bytes
	named = append(named, fmt.Sprintln(n)...) // want `appending fmt.Sprintln output builds a throwaway string; use fmt.Appendln\(named, ...\) \(Go 1.19\)$`
	plain := []byte(name)
	return buf, raw, plain, named
}

// Only the qualified call form fmt.Sprintf(...) is matched (design D106): a
// parenthesised callee is not reported.
func parenthesised(n int) []byte {
	return []byte((fmt.Sprintf)("n=%d", n))
}

// Spread arguments (D141): fmt.Append* takes the same ...any as fmt.Sprint*,
// so a spread call is reported like any other.
func spread(w io.Writer, format string, args []any) ([]byte, []byte, []byte, []byte) {
	buf := []byte("hdr:")
	buf = append(buf, fmt.Sprintf(format, args...)...) // want `appending fmt.Sprintf output builds a throwaway string; use fmt.Appendf\(buf, ...\) \(Go 1.19\)$`
	buf = append(buf, []byte(fmt.Sprint(args...))...)  // want `appending fmt.Sprint output builds a throwaway string; use fmt.Append\(buf, ...\) \(Go 1.19\)$`
	buf = append(buf, fmt.Sprintln(args...)...)        // want `appending fmt.Sprintln output builds a throwaway string; use fmt.Appendln\(buf, ...\) \(Go 1.19\)$`
	raw := []byte(fmt.Sprintf(format, args...))        // want `\[\]byte\(fmt.Sprintf\(...\)\) builds a throwaway string; use fmt.Appendf\(nil, ...\), which returns nil, not an empty slice, when the output is empty \(Go 1.19\)$`
	plain := []byte(fmt.Sprint(args...))               // want `\[\]byte\(fmt.Sprint\(...\)\) builds a throwaway string; use fmt.Append\(nil, ...\), which returns nil, not an empty slice, when the output is empty \(Go 1.19\)$`
	line := []byte(fmt.Sprintln(args...))              // want `\[\]byte\(fmt.Sprintln\(...\)\) builds a throwaway string; use fmt.Appendln\(nil, ...\), which returns nil, not an empty slice, when the output is empty \(Go 1.19\)$`
	w.Write([]byte(fmt.Sprintf(format, args...)))
	_ = plain
	return buf, raw, line, []byte(format)
}

// A named variadic wrapper is not fmt.Sprintf: only the fmt functions match.
func logf(format string, args ...any) []byte {
	return []byte(sprintf(format, args...))
}

func sprintf(format string, args ...any) string { return fmt.Sprintf(format, args...) }
