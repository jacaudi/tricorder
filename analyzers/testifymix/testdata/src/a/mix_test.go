package a

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type recorder struct{}

func (recorder) Error(args ...any) {}

func (recorder) Fatal(args ...any) {}

func TestMix(t *testing.T) {
	assert.Equal(t, 1, 1)
	t.Error("x")      // want `stdlib assertion t\.Error in a file that uses testify; use assert or require throughout the file \(go-standards §8\.2\)`
	t.Errorf("%d", 1) // want `stdlib assertion t\.Errorf in a file that uses testify`
	t.Fatal("x")      // want `stdlib assertion t\.Fatal in a file that uses testify`
	t.Fatalf("%d", 1) // want `stdlib assertion t\.Fatalf in a file that uses testify`
	t.Fail()          // want `stdlib assertion t\.Fail in a file that uses testify`
	t.FailNow()       // want `stdlib assertion t\.FailNow in a file that uses testify`
	(t.Error)("x")    // want `stdlib assertion t\.Error in a file that uses testify`
	t.Fatal(          // want `stdlib assertion t\.Fatal in a file that uses testify`
		"reported where the call starts",
	)
	t.Run("sub", func(t *testing.T) {
		t.Error("x") // want `stdlib assertion t\.Error in a file that uses testify`
	})
}

func TestNotAssertions(t *testing.T) {
	t.Log("x")
	t.Logf("%d", 1)
	t.Helper()
	t.Skip("x")
	t.SkipNow()
	t.Cleanup(func() {})
	recorder{}.Error("x")
	recorder{}.Fatal("x")
	fail := t.Fatal
	fail("a method value called through a variable is not followed")
}

func helper(tb testing.TB) {
	tb.Fatal("x") // want `stdlib assertion t\.Fatal in a file that uses testify`
}

func BenchmarkMix(b *testing.B) {
	b.Fatal("x") // want `stdlib assertion t\.Fatal in a file that uses testify`
}

func FuzzMix(f *testing.F) {
	f.Error("x") // want `stdlib assertion t\.Error in a file that uses testify`
}
