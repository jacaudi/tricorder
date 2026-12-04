package testident

import (
	"go/ast"
	"go/types"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/typeident"
)

// The import paths of testify's two assertion packages.
const (
	// AssertPath is the package whose assertions mark a test as failed.
	AssertPath = "github.com/stretchr/testify/assert"
	// RequirePath is the package whose assertions stop the test.
	RequirePath = "github.com/stretchr/testify/require"
)

const testingPath = "testing"

// Receiver names the testing type a method is called on.
type Receiver string

// The testing types Method recognises.
const (
	// T is testing.T.
	T Receiver = "T"
	// B is testing.B.
	B Receiver = "B"
	// F is testing.F.
	F Receiver = "F"
	// TB is the testing.TB interface.
	TB Receiver = "TB"
)

// Method returns the testing type call's method is called on and the
// method's name, when call invokes a method of package testing on a
// testing.T, testing.B, testing.F or testing.TB value. Otherwise recv is "".
//
// The method is resolved through go/types, and the static type of the
// receiver expression decides recv: T.Fatal and B.Fatal are the same method
// of an unexported embedded type, so the method cannot. A method whose own
// receiver is testing.TB is TB however it is reached: through an interface
// or a struct that embeds TB, or a type parameter constrained by it. A
// struct that embeds *testing.T, B or F is not recognised (design D115).
func Method(info *types.Info, call *ast.CallExpr) (recv Receiver, name string) {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return "", ""
	}
	selection := info.Selections[sel]
	if selection == nil {
		return "", ""
	}
	fn, ok := selection.Obj().(*types.Func)
	if !ok {
		return "", ""
	}
	for _, r := range []Receiver{T, B, F} {
		if typeident.IsOrPtr(selection.Recv(), testingPath, string(r)) {
			return r, fn.Name()
		}
	}
	if typeident.Is(fn.Signature().Recv().Type(), testingPath, string(TB)) {
		return TB, fn.Name()
	}
	return "", ""
}

// IsPtr reports whether t is a pointer to the testing type recv names:
// IsPtr(t, T) is true for *testing.T.
func IsPtr(t types.Type, recv Receiver) bool {
	ptr, ok := types.Unalias(t).(*types.Pointer)
	return ok && typeident.Is(ptr.Elem(), testingPath, string(recv))
}

// CanStop reports whether a value of type t can stop the running test with
// runtime.Goexit: t is *testing.T, *testing.B, *testing.F or testing.TB, or
// an interface or type parameter whose method set has a method that stops a
// test (testing.TB's FailNow, Fatal, Fatalf, SkipNow, Skip or Skipf), as
// testify's require.TestingT, gomock's TestReporter and a type parameter
// constrained by testing.TB do. A struct that embeds a testing type is not
// recognised (D115), nor is a concrete type with such a method.
func CanStop(t types.Type) bool {
	if t == nil {
		return false
	}
	if IsPtr(t, T) || IsPtr(t, B) || IsPtr(t, F) {
		return true
	}
	// A type parameter's underlying type is its constraint's interface.
	iface, ok := t.Underlying().(*types.Interface)
	if !ok {
		return false
	}
	for m := range iface.Methods() {
		if stopsName(m.Name()) {
			return true
		}
	}
	return false
}

// stopsName reports whether name is a testing.TB method that stops the
// test: FailNow, Fatal, Fatalf, SkipNow, Skip or Skipf.
func stopsName(name string) bool {
	switch name {
	case "FailNow", "Fatal", "Fatalf", "SkipNow", "Skip", "Skipf":
		return true
	}
	return false
}

// Stops reports whether call stops the running test with runtime.Goexit: a
// method in CanStop's list (FailNow, Fatal, Fatalf, SkipNow, Skip, Skipf)
// called on a testing type Method recognises; any function or method of
// testify's require but require.New and the require.TestingT methods other
// than FailNow; or testify assert's FailNow or FailNowf, as function or
// *assert.Assertions method. Unlike StopsVia, a testing method that only
// marks a failure or logs (Error, Log) is not a stop, nor is require.New,
// which only builds an *Assertions (this narrows design §5.0 and plan
// ruling 9).
func Stops(info *types.Info, call *ast.CallExpr) bool {
	if recv, name := Method(info, call); recv != "" {
		return stopsName(name)
	}
	fn, ok := typeutil.Callee(info, call).(*types.Func)
	if !ok || !testifyStops(fn) {
		return false
	}
	if recv := fn.Signature().Recv(); recv != nil {
		return fn.Name() == "FailNow" || !typeident.Is(recv.Type(), RequirePath, "TestingT")
	}
	return fn.Pkg().Path() != RequirePath || fn.Name() != "New"
}

// AlwaysStops reports whether call stops the running test on every path:
// a stopping testing method (Stops), or testify's require.Fail, FailNow and
// their f forms, as function or method, or assert's FailNow or FailNowf. A
// require assertion (NoError, Equal) returns when it holds.
func AlwaysStops(info *types.Info, call *ast.CallExpr) bool {
	if recv, name := Method(info, call); recv != "" {
		return stopsName(name)
	}
	fn, ok := typeutil.Callee(info, call).(*types.Func)
	return ok && testifyStops(fn) && strings.HasPrefix(fn.Name(), "Fail")
}

// StopsVia reports whether sel names a function or method that may stop the
// test with runtime.Goexit: any method of package testing or testify's
// require, reached through any value (an embedded testing.TB or *testing.T
// field, require.New(t), a suite's s.Require()), any function of require
// called as require.X(v, …), and testify's assert.FailNow and FailNowf, as
// function or method. Methods that cannot stop a test (Log, Helper) count too:
// a miss, never a false positive. Package testing's own functions (Short) do
// not stop a test.
func StopsVia(info *types.Info, sel *ast.SelectorExpr) bool {
	fn, ok := info.Uses[sel.Sel].(*types.Func)
	if !ok || fn.Pkg() == nil {
		return false
	}
	if fn.Pkg().Path() == testingPath {
		return fn.Signature().Recv() != nil // a method, not testing.Short
	}
	return testifyStops(fn)
}

// testifyStops reports whether fn is a testify function or method that stops
// the test: any of require's, and assert's FailNow and FailNowf.
func testifyStops(fn *types.Func) bool {
	if fn.Pkg() == nil {
		return false
	}
	switch fn.Pkg().Path() {
	case RequirePath:
		return true
	case AssertPath:
		return strings.HasPrefix(fn.Name(), "FailNow")
	}
	return false
}

// IsDoublePackage reports whether a package named name is where test doubles
// live: its name ends in test (footest, httptest). It is the one definition
// shared by testdouble and modcheck (D251). A name that merely ends in those
// letters, such as latest, matches too.
func IsDoublePackage(name string) bool {
	return strings.HasSuffix(name, "test")
}

// IsTestName reports whether name is a test, benchmark, fuzz or example name
// with the given prefix (Test, Benchmark, Fuzz or Example), as go test reads
// it: the prefix alone, or the prefix followed by a rune that is not a
// lower-case letter (cmd/go/internal/load.isTest).
func IsTestName(name, prefix string) bool {
	rest, ok := strings.CutPrefix(name, prefix)
	if !ok {
		return false
	}
	r, _ := utf8.DecodeRuneInString(rest)
	return rest == "" || !unicode.IsLower(r)
}
