package a

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

const defaultName = "anon"

type Opts struct {
	Name    string
	Timeout time.Duration
	Client  *http.Client
	Inner   struct{ Port int }
	Dflt    *Opts
}

// Val is used by value: a field of a local Val is not shared.
type Val struct {
	Name  string
	Port  int
	Inner struct{ Port int }
	Dflt  struct{ Name string }
	*Opts
}

type Level int

const levelInfo Level = 1

var defaultStringer fmt.Stringer = time.UTC

func singles(name string, n int, lv Level, ok bool, ratio float64, s fmt.Stringer, c *http.Client, fallback string) (string, int, Level, bool, float64, fmt.Stringer, *http.Client) {
	if name == "" { // want `^name is set to "anon" when zero; use name = cmp\.Or\(name, "anon"\) \(Go 1\.22\)$`
		name = "anon"
	}
	if n == 0 { // want `^n is set to 8 when zero; use n = cmp\.Or\(n, 8\) \(Go 1\.22\)$`
		n = 8
	}
	if lv == 0x0 { // want `^lv is set to levelInfo when zero; use lv = cmp\.Or\(lv, levelInfo\) \(Go 1\.22\)$`
		lv = levelInfo
	}
	if ok == false { // want `^ok is set to true when zero; use ok = cmp\.Or\(ok, true\) \(Go 1\.22\)$`
		ok = true
	}
	if ratio == 0.0 { // want `^ratio is set to 0\.5 when zero; use ratio = cmp\.Or\(ratio, 0\.5\) \(Go 1\.22\)$`
		ratio = 0.5
	}
	if (s) == nil { // want `^s is set to defaultStringer when zero; use s = cmp\.Or\(s, defaultStringer\) \(Go 1\.22\)$`
		s = defaultStringer
	}
	if c == nil { // want `^c is set to http\.DefaultClient when zero; use c = cmp\.Or\(c, http\.DefaultClient\) \(Go 1\.22\)$`
		c = http.DefaultClient
	}
	if name == "" { // want `^name is set to fallback when zero; use name = cmp\.Or\(name, fallback\) \(Go 1\.22\)$`
		name = fallback
	}
	return name, n, lv, ok, ratio, s, c
}

// A constant expression is a fallback; x may be a field of a local value.
func fields(v Val) Val {
	if v.Name == "" { // want `^v\.Name is set to v\.Dflt\.Name when zero; use v\.Name = cmp\.Or\(v\.Name, v\.Dflt\.Name\) \(Go 1\.22\)$`
		v.Name = v.Dflt.Name
	}
	if v.Inner.Port == 0 { // want `^v\.Inner\.Port is set to 80 when zero; use v\.Inner\.Port = cmp\.Or\(v\.Inner\.Port, 80\) \(Go 1\.22\)$`
		v.Inner.Port = 80
	}
	var o Opts
	if o.Timeout == 0 { // want `^o\.Timeout is set to 30 \* time\.Second when zero; use o\.Timeout = cmp\.Or\(o\.Timeout, 30 \* time\.Second\) \(Go 1\.22\)$`
		o.Timeout = 30 * time.Second
	}
	return v
}

func chains(name, host string, port int) (string, string, int) {
	if name == "" { // want `^name is set from 2 fallbacks in turn when zero; use name = cmp\.Or\(name, "a", defaultName\) \(Go 1\.22\)$`
		name = "a"
	}
	if name == "" {
		name = defaultName
	}
	if host == "" { // want `^host is set from 3 fallbacks in turn when zero; use host = cmp\.Or\(host, "h1", "h2", "h3"\) \(Go 1\.22\)$`
		host = "h1"
	}
	if host == "" {
		host = "h2"
	}
	if host == "" {
		host = "h3"
	}
	// A guard on another variable ends the chain.
	if port == 0 { // want `^port is set to 1 when zero; use port = cmp\.Or\(port, 1\) \(Go 1\.22\)$`
		port = 1
	}
	if name == "" { // want `^name is set to "z" when zero; use name = cmp\.Or\(name, "z"\) \(Go 1\.22\)$`
		name = "z"
	}
	// A guard on the same variable that does not qualify ends the chain.
	if host == "" { // want `^host is set to "x" when zero; use host = cmp\.Or\(host, "x"\) \(Go 1\.22\)$`
		host = "x"
	}
	if host == "" {
		host = os.Getenv("HOST")
	}
	return name, host, port
}

func folded() (string, string, string, time.Duration) {
	name := os.Getenv("NAME")
	if name == "" { // want `^name is set to defaultName when zero; use name := cmp\.Or\(os\.Getenv\("NAME"\), defaultName\) \(Go 1\.22\)$`
		name = defaultName
	}
	host := os.Getenv("HOST")
	if host == "" { // want `^host is set from 2 fallbacks in turn when zero; use host := cmp\.Or\(os\.Getenv\("HOST"\), "a", "b"\) \(Go 1\.22\)$`
		host = "a"
	}
	if host == "" {
		host = "b"
	}
	// An initializer longer than 40 characters prints as an ellipsis.
	long := fmt.Sprint("a fairly long initializer", "that runs on")
	if long == "" { // want `^long is set to "x" when zero; use long := cmp\.Or\(…, "x"\) \(Go 1\.22\)$`
		long = "x"
	}
	// A constant initializer is not folded, typed or not.
	d := time.Second
	if d == 0 { // want `^d is set to time\.Minute when zero; use d = cmp\.Or\(d, time\.Minute\) \(Go 1\.22\)$`
		d = time.Minute
	}
	return name, host, long, d
}

// An initializer that takes its type from the declaration would take another
// type in cmp.Or (cmp.Or(0, 2.0) is a float64; cmp.Or(1<<s, 'a') a rune), so
// the message does not fold it.
func notFolded(s uint) (int, int, string) {
	n := 0
	if n == 0 { // want `^n is set to 2 when zero; use n = cmp\.Or\(n, 2\) \(Go 1\.22\)$`
		n = 2
	}
	b := 1 << s
	if b == 0 { // want `^b is set to 'a' when zero; use b = cmp\.Or\(b, 'a'\) \(Go 1\.22\)$`
		b = 'a'
	}
	c := defaultName
	if c == "" { // want `^c is set to "x" when zero; use c = cmp\.Or\(c, "x"\) \(Go 1\.22\)$`
		c = "x"
	}
	// Not adjacent: a statement sits between the declaration and the guard.
	mode := os.Getenv("MODE")
	fmt.Println(mode)
	if mode == "" { // want `^mode is set to "dev" when zero; use mode = cmp\.Or\(mode, "dev"\) \(Go 1\.22\)$`
		mode = "dev"
	}
	// The statement before the guard assigns x, or declares another variable.
	mode = os.Getenv("MODE")
	if mode == "" { // want `^mode is set to "prod" when zero; use mode = cmp\.Or\(mode, "prod"\) \(Go 1\.22\)$`
		mode = "prod"
	}
	other := os.Getenv("OTHER")
	if mode == "" { // want `^mode is set to other when zero; use mode = cmp\.Or\(mode, other\) \(Go 1\.22\)$`
		mode = other
	}
	return n, b, c + mode
}

func nested(n int, name, dflt string) (string, func() string) {
	switch {
	case n > 0:
		if name == "" { // want `^name is set to "c" when zero; use name = cmp\.Or\(name, "c"\) \(Go 1\.22\)$`
			name = "c"
		}
	}
	select {
	default:
		if name == "" { // want `^name is set to "d" when zero; use name = cmp\.Or\(name, "d"\) \(Go 1\.22\)$`
			name = "d"
		}
	}
	return name, func() string {
		local := os.Getenv("LOCAL")
		if local == "" { // want `^local is set to dflt when zero; use local = cmp\.Or\(local, dflt\) \(Go 1\.22\)$`
			local = dflt
		}
		return local
	}
}

// A float fallback that is a constant cannot be a negative zero.
func floats(f float64) float64 {
	if f == 0 { // want `^f is set to 1\.5 when zero; use f = cmp\.Or\(f, 1\.5\) \(Go 1\.22\)$`
		f = 1.5
	}
	return f
}

func next() int { return 0 }

// The spec leaves a variable read unordered against a call: cmp.Or(next(), d)
// may read d before next() runs, and next may write d. An initializer with a
// call or receive folds only when every fallback is a constant.
func callOrder(v Val, n int, d int, ch chan int) (int, int, string, int64, int) {
	x := next()
	if x == 0 { // want `^x is set to d when zero; use x = cmp\.Or\(x, d\) \(Go 1\.22\)$`
		x = d
	}
	y := next()
	if y == 0 { // want `^y is set from 2 fallbacks in turn when zero; use y = cmp\.Or\(y, 3, d\) \(Go 1\.22\)$`
		y = 3
	}
	if y == 0 {
		y = d
	}
	name := v.Name
	if name == "" { // want `^name is set to defaultName when zero; use name := cmp\.Or\(v\.Name, defaultName\) \(Go 1\.22\)$`
		name = defaultName
	}
	wide := int64(n)
	if wide == 0 { // want `^wide is set to w when zero; use wide := cmp\.Or\(int64\(n\), w\) \(Go 1\.22\)$`
		wide = w
	}
	r := <-ch
	if r == 0 { // want `^r is set to d when zero; use r = cmp\.Or\(r, d\) \(Go 1\.22\)$`
		r = d
	}
	return x, y, name, wide, r
}

var w int64 = 9

// A fallback a function literal only reads is never written, so reading it
// even when x is set cannot race.
func readOnlyCapture(dflt string) func(string) string {
	return func(name string) string {
		if name == "" { // want `^name is set to dflt when zero; use name = cmp\.Or\(name, dflt\) \(Go 1\.22\)$`
			name = dflt
		}
		return name
	}
}

// A parenthesized fallback prints without its parentheses.
func parenFallback(name, dflt string) string {
	if name == "" { // want `^name is set to dflt when zero; use name = cmp\.Or\(name, dflt\) \(Go 1\.22\)$`
		name = (dflt)
	}
	return name
}
