package a

import (
	"fmt"
	"io"
	"log"
	"testing"

	"a/dep"
)

// ptrS, ptrE and both declare String or Error on the pointer only.
type ptrS struct{ n int }

func (p *ptrS) String() string { return fmt.Sprint(*p) }

type ptrE struct{ code int }

func (e *ptrE) Error() string { return fmt.Sprintf("code %v", *e) }

type both struct{}

func (*both) String() string { return "" }

func (*both) Error() string { return "" }

type box[T any] struct{ v T }

func (b *box[T]) String() string { return fmt.Sprint(*b) }

func warnf(format string, args ...any) { log.Printf(format, args...) }

// Reported: a value of such a type printed through Print kinds, through
// %s, %q, %x, %X (with or without #) and %v without #, by fmt, log,
// testing and wrappers.

func printed(w io.Writer, t *testing.T, s ptrS, e ptrE, b both, v dep.Version) {
	fmt.Println(s)               // want `^s is a ptrS value, but String is declared on \*ptrS, so fmt\.Println prints it without calling String; pass &s \(Effective Go: printing\)$`
	fmt.Println(ptrS{})          // want `^ptrS\{\} is a ptrS value, but String is declared on \*ptrS, so fmt\.Println prints it without calling String; pass a pointer to it \(Effective Go: printing\)$`
	fmt.Fprint(w, e)             // want `^e is a ptrE value, but Error is declared on \*ptrE, so fmt\.Fprint prints it without calling Error; pass &e`
	log.Print(b)                 // want `^b is a both value, but Error is declared on \*both, so log\.Print prints it without calling Error`
	t.Log(v)                     // want `^v is a a/dep\.Version value, but String is declared on \*a/dep\.Version, so t\.Log prints it`
	fmt.Printf("%s", s)          // want `^s is a ptrS value`
	fmt.Printf("%q", s)          // want `^s is a ptrS value`
	fmt.Printf("%x", s)          // want `^s is a ptrS value`
	fmt.Printf("%#X", s)         // want `^s is a ptrS value`
	fmt.Printf("%v", s)          // want `^s is a ptrS value, but String is declared on \*ptrS, so fmt\.Printf prints it`
	fmt.Printf("%+v", s)         // want `^s is a ptrS value`
	_ = fmt.Errorf("%v", e)      // want `^e is a ptrE value, but Error is declared on \*ptrE, so fmt\.Errorf prints it`
	fmt.Printf("%[1]s %[1]v", s) // want `^s is a ptrS value`
	warnf("%s", s)               // want `^s is a ptrS value, but String is declared on \*ptrS, so warnf prints it`
	fmt.Println(box[int]{})      // want `^box\[int\]\{\} is a box\[int\] value, but String is declared on \*box\[int\]`
	fmt.Printf("%d %s", 1, (s))  // want `^\(s\) is a ptrS value, but String is declared on \*ptrS, so fmt\.Printf prints it without calling String; pass &s \(Effective Go: printing\)$`
	aVeryLongLoggerVariableNameForThisTest := log.Default()
	aVeryLongLoggerVariableNameForThisTest.Println(s) // want `^s is a ptrS value, but String is declared on \*ptrS, so …\.Println prints it`
}

// Not reported: pointers, value methods, other verbs and %#v, non-constant
// formats, Format methods, map, chan and func types, interfaces, nested
// operands, spread calls, and the type's own String, Error and Format.

type valS struct{}

func (valS) String() string { return "" }

type mixed struct{}

func (mixed) Error() string { return "" }

func (*mixed) String() string { return "" }

type formatter struct{}

func (*formatter) String() string { return "" }

func (*formatter) Format(f fmt.State, verb rune) {}

type valueFormat struct{}

func (*valueFormat) String() string { return "" }

func (valueFormat) Format(f fmt.State, verb rune) {}

type pmap map[string]int

func (m *pmap) String() string { return "" }

type pchan chan int

func (c *pchan) String() string { return "" }

type pfunc func()

func (f *pfunc) String() string { return "" }

type wrongSig struct{}

func (*wrongSig) String(n int) string { return "" }

type stringer interface{ String() string }

func notPrinted(s ptrS, ps *ptrS, format string, args []any, i stringer, m pmap, c pchan, f pfunc) {
	fmt.Println(ps)
	fmt.Println(&s)
	fmt.Println(valS{}, mixed{}, formatter{}, valueFormat{}, wrongSig{})
	fmt.Printf("%d %#v %T", s, s, s)
	fmt.Printf("%p", ps)
	fmt.Printf(format, s)
	fmt.Println(m, c, f, i)
	fmt.Println([]ptrS{s})
	fmt.Println(args...)
	_ = fmt.Sprint(struct{ ptrS }{s})
}

// Inside String or Error of the type, as in ptrS and ptrE above, printing
// the value without its method is how the method avoids recursing. Other
// methods, and other types' values, are still reported.
func (b *both) describe() string { return fmt.Sprint(*b) } // want `^\*b is a both value, but Error is declared on \*both, so fmt\.Sprint prints it without calling Error; pass b \(Effective Go: printing\)$`

// Inside String of a type declared through an alias of its pointer
// (type P = *T), printing the value is still how the method avoids recursing.
type aliased struct{ n int }

type aliasedPtr = *aliased

func (p aliasedPtr) String() string { return fmt.Sprint(*p) }

type wrapper struct{ s ptrS }

func (w *wrapper) String() string {
	return fmt.Sprint(w.s) // want `^w\.s is a ptrS value, but String is declared on \*ptrS, so fmt\.Sprint prints it without calling String; pass &w\.s`
}
