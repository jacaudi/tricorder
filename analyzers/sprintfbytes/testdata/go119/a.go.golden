package a

import (
	"fmt"
	"io"
)

type Bytes []byte

func forms(w io.Writer, name string, n int) ([]byte, []byte, []byte, Bytes) {
	buf := []byte("hdr:")
	buf = append(buf, []byte(fmt.Sprintf("name=%s", name))...) // want `appending fmt.Sprintf output builds a throwaway string; use fmt.Appendf\(buf, ...\)`
	buf = append(buf, fmt.Sprint(n)...)                         // want `appending fmt.Sprint output builds a throwaway string; use fmt.Append\(buf, ...\)`
	raw := []byte(fmt.Sprintf("n=%d", n))                       // want `\[\]byte\(fmt.Sprintf\(...\)\) builds a throwaway string; use fmt.Appendf\(nil, ...\)`
	w.Write([]byte(fmt.Sprintf("n=%d", n)))
	var named Bytes
	named = append(named, fmt.Sprintln(n)...) // want `appending fmt.Sprintln output builds a throwaway string; use fmt.Appendln\(named, ...\)`
	plain := []byte(name)
	return buf, raw, plain, named
}

// Only the qualified call form fmt.Sprintf(...) is matched (design D106): a
// parenthesised callee is not reported.
func parenthesised(n int) []byte {
	return []byte((fmt.Sprintf)("n=%d", n))
}
