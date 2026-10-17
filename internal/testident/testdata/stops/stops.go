package stops

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type embedsTB struct{ testing.TB }

type embedsT struct{ *testing.T }

// An unrelated type's Fatal is not a method of package testing.
type closer struct{}

func (closer) Fatal(args ...any) {}

// The testing methods in CanStop's list stop the test, through any testing
// type; the ones that only mark a failure or log do not.
func testingMethods(t *testing.T, b *testing.B, f *testing.F, tb testing.TB, e embedsTB, h embedsT, c closer) {
	t.Fatal("x")      // want `^stops$`
	t.Fatalf("x")     // want `^stops$`
	t.FailNow()       // want `^stops$`
	t.SkipNow()       // want `^stops$`
	t.Skip("x")       // want `^stops$`
	t.Skipf("x")      // want `^stops$`
	b.Fatal("x")      // want `^stops$`
	f.Skip()          // want `^stops$`
	tb.Fatalf("x")    // want `^stops$`
	e.FailNow()       // want `^stops$`
	(t.Fatal)("x")    // want `^stops$`
	defer t.SkipNow() // want `^stops$`
	go func() {
		t.Fatal("x") // want `^stops$`
	}()
	t.Error("x")
	t.Errorf("x")
	t.Fail()
	t.Log("x")
	t.Logf("x")
	t.Helper()
	_ = tb.Skipped()
	h.Fatal("x") // a struct embedding *testing.T is not recognised (D115)
	c.Fatal("x")
	_ = testing.Short()
}

// A type parameter constrained by testing.TB reaches TB's methods.
func typeParam[T testing.TB](t T) {
	t.Fatal("x") // want `^stops$`
	t.Log("x")
}

// Every function and method of testify's require stops the test (design
// §5.0) except require.New, which only builds an *Assertions, and the
// require.TestingT methods other than FailNow; of assert's, only FailNow and
// FailNowf, as a function or an *assert.Assertions method.
func testify(t *testing.T, rt require.TestingT) {
	r := require.New(t)
	a := assert.New(t)
	rt.FailNow() // want `^stops$`
	rt.Errorf("x")
	require.NoError(t, nil)      // want `^stops$`
	require.Equalf(t, 1, 1, "x") // want `^stops$`
	r.Equal(1, 1)                // want `^stops$`
	assert.FailNow(t, "x")       // want `^stops$`
	assert.FailNowf(t, "x", "y") // want `^stops$`
	a.FailNow("x")               // want `^stops$`
	assert.NoError(t, nil)
	a.NoError(nil)
	assert.Equal(t, 1, 1)
}
