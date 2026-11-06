// Package a calls print and printf functions of every kind printident.Split
// accepts, and some it rejects.
package a

import (
	"fmt"
	"io"
	"log"
	"testing"

	"a/dep"
)

func calls(w io.Writer, t *testing.T, err error, args []any) {
	fmt.Printf("%d %s", 1, "x")             // want `^Printf printf lead=0 ops=2 spread=false verbs=d0,s1$`
	fmt.Fprintf(w, "%#v %x", err, 2)        // want `^Fprintf printf lead=1 ops=2 spread=false verbs=v0#,x1$`
	fmt.Println("a", 1)                     // want `^Println print lead=0 ops=2 spread=false verbs=-$`
	fmt.Fprint(w, "a")                      // want `^Fprint print lead=1 ops=1 spread=false verbs=-$`
	_ = fmt.Errorf("%w", err)               // want `^Errorf printf lead=0 ops=1 spread=false verbs=w0$`
	log.Printf("%[2]d %[1]s", "a", 1)       // want `^Printf printf lead=0 ops=2 spread=false verbs=d1,s0$`
	log.Print("x")                          // want `^Print print lead=0 ops=1 spread=false verbs=-$`
	fmt.Printf("%*d %#[1]x", 5, 1)          // want `^Printf printf lead=0 ops=2 spread=false verbs=d1,x0#$`
	t.Errorf("%q", "x")                     // want `^Errorf printf lead=0 ops=1 spread=false verbs=q0$`
	(*testing.T).Logf(t, "%v", 1)           // want `^Logf printf lead=1 ops=1 spread=false verbs=v0$`
	warnf("%d", 1)                          // want `^warnf printf lead=0 ops=1 spread=false verbs=d0$`
	dep.Warnf("%s", "x")                    // want `^Warnf printf lead=0 ops=1 spread=false verbs=s0$`
	dep.Tracef(1, "%d", 2)                  // want `^Tracef printf lead=1 ops=1 spread=false verbs=d0$`
	gprintf("p", "%s", "x")                 // want `^gprintf printf lead=1 ops=1 spread=false verbs=s0$`
	fmt.Println(args...)                    // want `^Println print lead=0 ops=0 spread=true verbs=-$`
	notef("x")                              // want `^notef printf rejected$`
	fmt.Println(pair())                     // want `^Println print rejected$`
	printf := fmt.Printf
	printf("%d", 1)
}

// warnf is a printf wrapper declared in this package.
func warnf(format string, args ...any) {
	fmt.Printf(format, args...) // want `^Printf printf lead=0 ops=0 spread=true verbs=-$`
}

// gprintf is a generic printf wrapper.
func gprintf[T any](prefix T, format string, args ...any) {
	fmt.Print(prefix)           // want `^Print print lead=0 ops=1 spread=false verbs=-$`
	fmt.Printf(format, args...) // want `^Printf printf lead=0 ops=0 spread=true verbs=-$`
}

// notef has a name the test adds to printf's -funcs list, so printf's Kind
// calls it a printf function whatever its signature.
func notef(text string) {}

func pair() (int, int) { return 1, 2 }
