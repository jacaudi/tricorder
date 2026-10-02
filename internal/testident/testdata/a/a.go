package a

import "testing"

type wrapT struct{ *testing.T }

type wrapB struct{ *testing.B }

type wrapTB struct{ testing.TB }

type widerTB interface {
	testing.TB
	Extra()
}

type holder struct {
	t    *testing.T
	hook func()
}

type aliasT = testing.T

type ptrT = *testing.T

type local struct{}

func (local) Fatal(args ...any) {}

func (local) Run(name string, f func(*testing.T)) bool { return true } // want `is T`

func direct(t *testing.T, b *testing.B, f *testing.F, tb testing.TB) { // want `is T` `is B`
	t.Fatal("x")                    // want `T Fatal`
	t.Errorf("%d", 1)               // want `T Errorf`
	t.Chdir("x")                    // want `T Chdir`
	t.Log("x")                      // want `T Log`
	(t).FailNow()                   // want `T FailNow`
	(t.Fatal)("x")                  // want `T Fatal`
	b.Fatal("x")                    // want `B Fatal`
	b.ResetTimer()                  // want `B ResetTimer`
	f.Fatalf("%d", 1)               // want `F Fatalf`
	f.Add(1)                        // want `F Add`
	tb.Error("x")                   // want `TB Error`
	tb.Helper()                     // want `TB Helper`
	t.Run("x", func(t *testing.T) { // want `T Run` `is T`
		t.Fail() // want `T Fail`
	})
}

func throughGoTypes[X testing.TB](t *testing.T, tb testing.TB, x X, wide widerTB, al *aliasT, v testing.T) { // want `is T` `is T`
	wrapTB{tb}.Fatal("x")      // want `TB Fatal`
	x.Fatal("x")               // want `TB Fatal`
	wide.Fatal("x")            // want `TB Fatal`
	al.Fatal("x")              // want `T Fatal`
	holder{t: t}.t.Fatal("x")  // want `T Fatal`
	(*testing.T).Fatal(t, "x") // want `T Fatal`
	v.Fatal("x")               // want `T Fatal`
}

// A struct that embeds *testing.T or *testing.B is not recognised: the
// static type of the receiver decides (design D115).
func embedded(t *testing.T, b *testing.B) { // want `is T` `is B`
	wrapT{t}.Fatal("x")
	wrapB{b}.Fatal("x")
}

func aliasedPointer(p ptrT) { // want `is T`
	p.Fatal("x") // want `T Fatal`
}

func notTestingMethods(t *testing.T, m *testing.M, pb *testing.PB, pp **testing.T) { // want `is T`
	local{}.Fatal("x")
	local{}.Run("x", nil)
	holder{t: t}.hook()
	wide(nil).Extra()
	m.Run()
	pb.Next()
	testing.Short()
	fatal := t.Fatal
	fatal("x")
	_ = pp
}

func wide(w widerTB) widerTB { return w }
