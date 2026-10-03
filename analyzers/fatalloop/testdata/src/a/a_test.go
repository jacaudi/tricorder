package a

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRangeLoop(t *testing.T) {
	for _, tc := range cases() {
		if got := double(tc.in); got != tc.want {
			t.Fatalf("double(%d) = %d, want %d", tc.in, got, tc.want) // want `t\.Fatalf in a loop stops at the first failing case; use t\.Error and continue, or a t\.Run subtest \(Go test comments: keep going\)`
		}
	}
}

func TestForLoop(t *testing.T) {
	for i := 0; i < 3; i++ {
		t.Fatal("x") // want `t\.Fatal in a loop stops at the first failing case`
	}
}

func TestBareLoop(t *testing.T) {
	for {
		t.FailNow() // want `t\.FailNow in a loop stops at the first failing case`
	}
}

func TestCallForms(t *testing.T) {
	for range 3 {
		(t.Fatal)("x") // want `t\.Fatal in a loop stops at the first failing case`
		t.Fatal(       // want `t\.Fatal in a loop stops at the first failing case`
			"reported where the call starts",
		)
		defer t.Fatal("x") // want `t\.Fatal in a loop stops at the first failing case`
	}
}

func TestNestedStatements(t *testing.T) {
	for i := range 3 {
		switch i {
		case 0:
			t.Fatal("x") // want `t\.Fatal in a loop stops at the first failing case`
		}
		{
			t.Fatal("x") // want `t\.Fatal in a loop stops at the first failing case`
		}
		for range 2 {
			t.Fatal("x") // want `t\.Fatal in a loop stops at the first failing case`
		}
	}
}

func TestLoopInsideALiteral(t *testing.T) {
	t.Run("sub", func(t *testing.T) {
		for range 3 {
			t.Fatal("x") // want `t\.Fatal in a loop stops at the first failing case`
		}
	})
}

func helperLoop(tb testing.TB) {
	for range 3 {
		tb.Fatal("x") // want `t\.Fatal in a loop stops at the first failing case`
	}
}

// The known false positive: a poll loop that fails on timeout.
func TestPollLoop(t *testing.T) {
	deadline := time.Now().Add(time.Second)
	for {
		if time.Now().After(deadline) {
			t.Fatal("timeout") // want `t\.Fatal in a loop stops at the first failing case`
		}
	}
}

func TestSetupShape(t *testing.T) {
	for range 3 {
		err := load()
		if err != nil {
			t.Fatal(err)
		}
		if err := load(); err != nil {
			t.Fatalf("load: %v", err)
		}
		if (err) != (nil) {
			t.FailNow()
		}
		if err != nil {
			t.Log("more than one statement")
			t.Fatal(err)
		}
		// An else-if is an if statement of its own, so its body is the setup
		// shape too (design D117); a plain else is not.
		if double(1) == 2 {
			t.Log("x")
		} else if err != nil {
			t.Fatal(err)
		}
	}
}

func TestNotTheSetupShape(t *testing.T) {
	for range 3 {
		err := load()
		if nil != err {
			t.Fatal(err) // want `t\.Fatal in a loop stops at the first failing case`
		}
		if err == nil {
			t.Fatal("x") // want `t\.Fatal in a loop stops at the first failing case`
		}
		if err != errSentinel {
			t.Fatal(err) // want `t\.Fatal in a loop stops at the first failing case`
		}
		if err != nil && double(1) == 2 {
			t.Fatal(err) // want `t\.Fatal in a loop stops at the first failing case`
		}
		if err != nil {
			t.Log(err)
		} else {
			t.Fatal("x") // want `t\.Fatal in a loop stops at the first failing case`
		}
		if err != nil {
			{
				t.Fatal(err) // want `t\.Fatal in a loop stops at the first failing case`
			}
		}
		if err != nil {
			if double(1) == 2 {
				t.Fatal(err) // want `t\.Fatal in a loop stops at the first failing case`
			}
		}
		if err != nil {
			defer t.Fatal(err) // want `t\.Fatal in a loop stops at the first failing case`
		}
		if typed := loadTyped(); typed != nil {
			t.Fatal(typed) // want `t\.Fatal in a loop stops at the first failing case`
		}
		if res := loadResult(); res.err != nil {
			t.Fatal(res.err) // want `t\.Fatal in a loop stops at the first failing case`
		}
		if got := double(1); got != 2 {
			t.Fatal(got) // want `t\.Fatal in a loop stops at the first failing case`
		}
	}
}

func TestSetupShapeAroundTheLoop(t *testing.T) {
	err := load()
	if err != nil {
		for range 3 {
			t.Fatal(err) // want `t\.Fatal in a loop stops at the first failing case`
		}
	}
}

func TestLiteralIsABoundary(t *testing.T) {
	for _, tc := range cases() {
		t.Run("sub", func(t *testing.T) {
			t.Fatal(tc.in)
		})
		go func() {
			t.Fatal("x")
		}()
		check := func() {
			t.FailNow()
		}
		check()
	}
}

func TestNotInALoop(t *testing.T) {
	t.Fatal("x")
	if double(1) != 2 {
		t.Fatalf("%d", 1)
	}
}

func TestOtherMethods(t *testing.T) {
	for range 3 {
		t.Error("x")
		t.Errorf("%d", 1)
		t.Fail()
		t.Log("x")
		t.Skip("x")
		recorder{}.Fatal("x")
		require.NoError(t, load())
		require.New(t).NoError(load())
	}
}

func BenchmarkLoop(b *testing.B) {
	for b.Loop() {
		b.Fatal("x")
	}
}

func FuzzLoop(f *testing.F) {
	for range 3 {
		f.Fatal("x")
	}
}

// A function with no body, one implemented in assembly, has nothing to check.
func implementedElsewhere(t *testing.T)
