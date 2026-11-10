package a

import (
	"errors"
	"fmt"
	"io"
	"log"
	"testing"
)

type name string

type label struct{ text string }

func (l label) String() string { return l.text }

type ptrLabel struct{ text string }

func (l *ptrLabel) String() string { return l.text }

// UP-106: a hand-quoted %s of a string, []byte, error or Stringer in a
// human-output call.

func quoted(w io.Writer, t *testing.T, s string, n name, b []byte, err error, l label, pl *ptrLabel) {
	fmt.Printf("name is '%s'\n", s)              // want `^'%s' quotes the value by hand; use %q, which adds double quotes and Go escapes, so an empty or control-character value stays visible \(Google style: use %q\)$`
	log.Printf("open \"%s\"", s)                 // want `^"%s" quotes the value by hand; use %q`
	_ = fmt.Errorf("open \"%s\": %w", s, err)    // want `^"%s" quotes the value by hand`
	fmt.Fprintf(w, "'%s'", n)                    // want `^'%s' quotes the value by hand`
	t.Logf("got '%s'", b)                        // want `^'%s' quotes the value by hand`
	fmt.Printf("'%s'", err)                      // want `^'%s' quotes the value by hand`
	fmt.Printf("'%s'", l)                        // want `^'%s' quotes the value by hand`
	fmt.Printf("'%s'", pl)                       // want `^'%s' quotes the value by hand`
	fmt.Printf("%d: '%s' or \"%s\"", 1, s, s)    // want `^'%s' quotes the value by hand`
	fmt.Printf("%d \"%s\" '%s'", 1, []int{1}, s) // want `^'%s' quotes the value by hand`
	const format = "key '%s'"
	fmt.Printf(format, s) // want `^'%s' quotes the value by hand`
}

// Not reported: Sprintf and Appendf output, %v forms, operands %q prints
// differently, formats fmt rejects, spread calls and non-constant formats.

// fmtLabel has a String method, but fmt prints it through Format for %s and
// %q alike.
type fmtLabel struct{}

func (fmtLabel) String() string { return "" }

func (fmtLabel) Format(fmt.State, rune) {}

func notQuoted(s string, args []any, any1 any, list []string, p ptrLabel, fl fmtLabel, format string) {
	_ = fmt.Sprintf("SET x='%s'", s)
	_ = fmt.Appendf(nil, "'%s'", s)
	fmt.Printf("'%v' \"%v\"", s, s)
	fmt.Printf("'%s'", list)
	fmt.Printf("'%s'", any1)
	fmt.Printf("'%s'", p)
	fmt.Printf("'%s'", fl)
	fmt.Printf("'%s' %d", s)
	fmt.Printf("'%s'", args...)
	fmt.Printf(format, s)
	fmt.Println("'%s'", s)
	_ = errors.New("'%s'")
}
