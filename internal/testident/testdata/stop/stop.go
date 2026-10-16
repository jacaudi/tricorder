package stop

import "testing"

func canstop(e any) {}

type embeds struct{ testing.TB }

type wrapper struct{ *testing.T }

func values(t *testing.T, b *testing.B, f *testing.F, tb testing.TB, e embeds, w wrapper, pb *testing.PB, m *testing.M) {
	canstop(t)  // want `^can stop$`
	canstop(b)  // want `^can stop$`
	canstop(f)  // want `^can stop$`
	canstop(tb) // want `^can stop$`
	canstop(*t) // want `^cannot stop$`
	canstop(e)  // want `^cannot stop$`
	canstop(w)  // want `^cannot stop$`
	canstop(pb) // want `^cannot stop$`
	canstop(m)  // want `^cannot stop$`
}

// Interfaces with a method that stops a test, as require.TestingT has
// FailNow, and ones without.
type (
	failNow interface{ FailNow() }
	skipNow interface{ SkipNow() }
	fatal   interface{ Fatal(args ...any) }
	skip    interface{ Skip(args ...any) }
	fatalf  interface {
		Fatalf(format string, args ...any)
	}
	skipf interface {
		Skipf(format string, args ...any)
	}
	errorf interface {
		Errorf(format string, args ...any)
	}
	embedded interface{ failNow }
)

// A concrete type with a FailNow method is not an interface.
type concrete struct{}

func (concrete) FailNow() {}

func interfaces(a failNow, b skipNow, c fatal, d skip, e embedded, f errorf, g error, h concrete, i fatalf, j skipf) {
	canstop(a) // want `^can stop$`
	canstop(b) // want `^can stop$`
	canstop(c) // want `^can stop$`
	canstop(d) // want `^can stop$`
	canstop(e) // want `^can stop$`
	canstop(f) // want `^cannot stop$`
	canstop(g) // want `^cannot stop$`
	canstop(h) // want `^cannot stop$`
	canstop(i) // want `^can stop$`
	canstop(j) // want `^can stop$`
}

// A type parameter whose constraint has a method that stops a test.
func typeParams[TB testing.TB, F failNow, E errorf, A any](tb TB, f F, e E, a A) {
	canstop(tb) // want `^can stop$`
	canstop(f)  // want `^can stop$`
	canstop(e)  // want `^cannot stop$`
	canstop(a)  // want `^cannot stop$`
}
