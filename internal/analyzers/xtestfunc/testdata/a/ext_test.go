package a_test

import (
	"fmt"
	"testing"

	"a"
)

func TestExternal(t *testing.T) { // want `TestExternal is in the external test package a_test; move it into package a next to the code, keeping only Example functions external \(go-standards §8\.1\)`
	_ = a.Add(1, 2)
}

func BenchmarkExternal(b *testing.B) { // want `BenchmarkExternal is in the external test package a_test; move it into package a`
	for b.Loop() {
		a.Add(1, 2)
	}
}

func FuzzExternal(f *testing.F) { // want `FuzzExternal is in the external test package a_test; move it into package a`
	f.Fuzz(func(t *testing.T, x, y int) { a.Add(x, y) })
}

// A bare Test and an underscore after the prefix are tests to go test.
func Test(t *testing.T) { _ = t } // want `Test is in the external test package a_test`

func Test_underscore(t *testing.T) { _ = t } // want `Test_underscore is in the external test package a_test`

// Example functions belong here.
func ExampleAdd() {
	fmt.Println(a.Add(1, 2))
	// Output: 3
}

// TestMain is not a test: its parameter is a *testing.M.
func TestMain(m *testing.M) { m.Run() }

// A lower-case letter after the prefix is not a test name.
func Testlower(t *testing.T) { _ = t }

func helper(t *testing.T) { _ = t }

func helperB(b *testing.B) { _ = b }

func helperF(f *testing.F) { _ = f }

// A method is not a test.
type suite struct{}

func (suite) TestMethod(t *testing.T) { _ = t }

// A function literal named by a variable is not a declaration.
var TestVar = func(t *testing.T) { _ = t }
