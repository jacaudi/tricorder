package a

import (
	"runtime"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A Do literal that touches anything able to stop a test is not reported:
// t.Skip, t.Fatal and require.X(t, ...) call runtime.Goexit, which
// sync.OnceFunc and OnceValue turn into panic(nil). Test helpers outside
// _test.go files hold such values.
func skipInDo(t *testing.T) func() *Config {
	var once sync.Once
	var c *Config
	return func() *Config {
		once.Do(func() {
			if testing.Short() {
				t.Skip("no server")
			}
			c = load()
		})
		return c
	}
}

func fatalInDo(t *testing.T) func() {
	var once sync.Once
	return func() {
		once.Do(func() {
			if _, err := loadErr(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func mustLoad(tb testing.TB) *Config {
	tb.Helper()
	return load()
}

func helperInDo(t *testing.T) func() *Config {
	var once sync.Once
	var c *Config
	return func() *Config {
		once.Do(func() { c = mustLoad(t) })
		return c
	}
}

// A package-level testing.TB counts too.
var (
	tbOnce sync.Once
	tbVal  testing.TB
)

func useTB() { tbOnce.Do(func() { tbVal.Log("once") }) }

// A *testing.T that is a call result, as a suite's s.T() is.
type suite struct{ t *testing.T }

func (s *suite) T() *testing.T { return s.t }

func (s *suite) skipViaCall() func() {
	var once sync.Once
	return func() {
		once.Do(func() { s.T().Skip("no server") })
	}
}

// An interface whose method set can stop a test, as require.TestingT's
// FailNow does.
type testingT interface {
	Errorf(format string, args ...any)
	FailNow()
}

func requireLike(t testingT) func() {
	var once sync.Once
	return func() {
		once.Do(func() { t.FailNow() })
	}
}

// A type parameter constrained by testing.TB.
func generic[T testing.TB](t T) func() {
	var once sync.Once
	return func() {
		once.Do(func() { t.Skip("x") })
	}
}

// runtime.Goexit in a local literal.
func goexitInDo() func() {
	var once sync.Once
	return func() {
		once.Do(func() { runtime.Goexit() })
	}
}

// An interface that can only mark a test failed, as assert.TestingT, does
// not stop it: reported.
type assertT interface {
	Errorf(format string, args ...any)
}

func assertLike(t assertT) func() {
	var once sync.Once
	return func() {
		once.Do(func() { t.Errorf("x") }) // want `^sync\.Once once only guards the function literal; use sync\.OnceFunc\(`
	}
}

// An interface whose only stopping method is Fatalf, as gomock's
// TestReporter: Fatalf stops the test with runtime.Goexit.
type reporter interface {
	Errorf(format string, args ...any)
	Fatalf(format string, args ...any)
}

func gomockLike(t reporter) func() {
	var once sync.Once
	return func() {
		once.Do(func() { t.Fatalf("x") })
	}
}

// A method of package testing reached through an embedded field stops the
// test as t.Fatal does.
type embedsTB struct{ testing.TB }

func embeddedTB(e embedsTB) func() {
	var once sync.Once
	return func() {
		once.Do(func() { e.Fatal("x") })
	}
}

type embedsT struct{ *testing.T }

func embeddedT(h embedsT) func() {
	var once sync.Once
	return func() {
		once.Do(func() { h.Skip("x") })
	}
}

// testify's require functions stop the test whatever their first argument,
// and assert.FailNow does through a TestingT that has FailNow.
func requireFunc(h embedsT) func() {
	var once sync.Once
	return func() {
		once.Do(func() { require.NoError(h, nil) })
	}
}

func assertFailNow(t assertT) func() {
	var once sync.Once
	return func() {
		once.Do(func() { assert.FailNow(t, "x") })
	}
}

// assert's other functions only mark the test failed: reported.
func assertNoError(t assertT) func() {
	var once sync.Once
	return func() {
		once.Do(func() { assert.NoError(t, nil) }) // want `^sync\.Once once only guards the function literal; use sync\.OnceFunc\(`
	}
}
