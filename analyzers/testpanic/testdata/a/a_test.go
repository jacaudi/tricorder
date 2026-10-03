package a

import (
	"fmt"
	"os"
	"testing"
)

func TestPanics(t *testing.T) {
	if Parse("x") != 1 {
		panic("wrong length") // want `panic in a test; use t\.Fatal or t\.FailNow \(Uber Go style: don't panic\)`
	}
}

func helper(n int) {
	if n < 0 {
		panic("negative") // want `panic in a test`
	}
}

func TestSubtest(t *testing.T) {
	t.Run("sub", func(t *testing.T) {
		panic("in a closure") // want `panic in a test`
	})
}

// The report sits on the panic call's first line.
func TestMultiLine(t *testing.T) {
	panic( // want `panic in a test`
		fmt.Sprintf("%d",
			1),
	)
}

func TestParenthesised(t *testing.T) {
	(panic)("still the builtin") // want `panic in a test`
}

func TestShadowed(t *testing.T) {
	panic := func(string) {}
	panic("a local func, not the builtin")
}

// A function that recovers its own panic is exempt.
func TestRecovers(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("no panic")
		}
	}()
	panic("recovered above")
}

// So is a literal inside a recovering function.
func TestRecoversAroundClosure(t *testing.T) {
	defer func() { _ = recover() }()
	func() {
		panic("recovered by the test function")
	}()
}

// And a recovering literal, whatever is around it.
func TestRecoveringClosure(t *testing.T) {
	t.Run("sub", func(t *testing.T) {
		defer func() { _ = recover() }()
		panic("recovered by the closure")
	})
}

// A recover anywhere in the test function's body counts, a sibling literal
// included (design §5.6: "anywhere, nested literals included").
func TestRecoverInSibling(t *testing.T) {
	t.Run("a", func(t *testing.T) { _ = recover() })
	t.Run("b", func(t *testing.T) {
		panic("the test function's body holds a recover")
	})
}

// A recover in another function does not count.
func recoversAlone() { _ = recover() }

func TestRecoverElsewhere(t *testing.T) {
	recoversAlone()
	panic("recoversAlone does not recover this") // want `panic in a test`
}

// Nor does a sibling literal with no function declaration around both.
var siblings = []func(){
	func() { _ = recover() },
	func() { panic("no recover around this one") }, // want `panic in a test`
}

// Must* helpers and init are exempt in libpanic, not here: a test helper
// takes t and calls t.Fatal.
func mustParse(s string) int {
	if s == "" {
		panic("empty") // want `panic in a test`
	}
	return len(s)
}

func init() {
	if os.Getenv("A_TEST") == "panic" {
		panic("init in a test file") // want `panic in a test`
	}
}

func TestMain(m *testing.M) {
	if os.Getenv("A_TEST") == "main" {
		panic("no t here") // want `panic in a test`
	}
	os.Exit(m.Run())
}

func ExampleParse() {
	if Parse("x") != 1 {
		panic("wrong length") // want `panic in a test`
	}
	// Output:
}

func BenchmarkParse(b *testing.B) {
	for b.Loop() {
		if Parse("x") != 1 {
			panic("wrong length") // want `panic in a test`
		}
	}
}

// A hand-written fake: a known false positive (design §7.6).
type fake struct{}

func (fake) Unused() { panic("not implemented") } // want `panic in a test`

var fail = func() {
	panic("package-level literal") // want `panic in a test`
}

// A package-level literal that recovers its own panic is exempt, with no
// function declaration around it.
var recovering = func() {
	defer func() { _ = recover() }()
	panic("recovered by the literal")
}
