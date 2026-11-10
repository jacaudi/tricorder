package a

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type holder struct{ a *assert.Assertions }

type runner struct{}

func (runner) Run(name string, f func(t *testing.T)) bool { return true }

func use(*assert.Assertions) {}

func TestAssertReuse(t *testing.T) {
	a := assert.New(t)
	a.True(true)
	t.Run("first", func(t *testing.T) {
		a.True(true) // want `a is bound to the parent test; failures inside this t\.Run are reported against the parent and the subtest shows PASS, so call assert\.New\(t\) inside the closure \(samber testing\)`
		a.Equal(1, 1)
	})
	t.Run("second", func(t *testing.T) {
		a.Equal(1, 1) // want `a is bound to the parent test; failures inside this t\.Run are reported against the parent`
	})
}

func TestRequireReuse(t *testing.T) {
	must := require.New(t)
	t.Run("sub", func(t *testing.T) {
		must.NoError(nil) // want `must is bound to the parent test; a failure inside this t\.Run stops the subtest and the rest of the parent, and is reported against the parent, so call require\.New\(t\) inside the closure \(samber testing\)`
	})
}

func TestBothInOneSubtest(t *testing.T) {
	a, r := assert.New(t), require.New(t)
	t.Run("sub", func(t *testing.T) {
		r.NoError(nil) // want `r is bound to the parent test; a failure inside this t\.Run stops`
		a.True(true)   // want `a is bound to the parent test; failures inside this t\.Run are reported`
	})
}

func TestAssignmentForms(t *testing.T) {
	var declared = assert.New(t)
	var later *assert.Assertions
	later = assert.New(t)
	paren := (assert.New)((t))
	whole := (assert.New(t))
	t.Run("sub", func(t *testing.T) {
		declared.True(true) // want `declared is bound to the parent test`
		later.True(true)    // want `later is bound to the parent test`
		paren.True(true)    // want `paren is bound to the parent test`
		whole.True(true)    // want `whole is bound to the parent test`
	})
}

func TestReferenceForms(t *testing.T) {
	a := assert.New(t)
	t.Run("argument", func(t *testing.T) {
		use(a) // want `a is bound to the parent test`
	})
	t.Run("nested literal", func(t *testing.T) {
		t.Cleanup(func() {
			a.True(true) // want `a is bound to the parent test`
		})
	})
	t.Run("unnamed parameter", func(*testing.T) {
		a.True(true) // want `a is bound to the parent test`
	})
	t.Run("parenthesised literal", (func(t *testing.T) {
		a.True(true) // want `a is bound to the parent test`
	}))
}

// The innermost literal's reference is the first one in both literals; it is
// reported once.
func TestNestedSubtests(t *testing.T) {
	a := assert.New(t)
	t.Run("outer", func(t *testing.T) {
		t.Run("inner", func(t *testing.T) {
			a.True(true) // want `a is bound to the parent test`
		})
	})
}

func TestNestedSubtestsEachReported(t *testing.T) {
	a := assert.New(t)
	t.Run("outer", func(t *testing.T) {
		a.True(true) // want `a is bound to the parent test`
		t.Run("inner", func(t *testing.T) {
			a.True(true) // want `a is bound to the parent test`
		})
	})
}

func TestBoundToAnOuterSubtest(t *testing.T) {
	t.Run("outer", func(t *testing.T) {
		a := assert.New(t)
		a.True(true)
		t.Run("inner", func(t *testing.T) {
			a.True(true) // want `a is bound to the parent test`
		})
	})
}

func helperReuse(t *testing.T) {
	a := assert.New(t)
	t.Run("sub", func(t *testing.T) {
		a.True(true) // want `a is bound to the parent test`
	})
}

func TestOwnBinding(t *testing.T) {
	t.Run("sub", func(t *testing.T) {
		a := assert.New(t)
		a.True(true)
		r := require.New(t)
		r.NoError(nil)
	})
}

func TestReboundInside(t *testing.T) {
	a := assert.New(t)
	t.Run("sub", func(t *testing.T) {
		a = assert.New(t)
		a.True(true)
	})
}

func TestNotAParameter(t *testing.T) {
	local := t
	a := assert.New(local)
	t.Run("sub", func(t *testing.T) {
		a.True(true)
	})
}

// The design names a *testing.T parameter; a testing.TB one is not followed.
func boundToATB(t *testing.T, tb testing.TB) {
	r := require.New(tb)
	t.Run("sub", func(t *testing.T) {
		r.NoError(nil)
	})
}

func benchmarkSubtest(t *testing.T, b *testing.B) {
	a := assert.New(t)
	b.Run("not a testing.T", func(b *testing.B) {
		a.True(true)
	})
}

// A function with no body, one implemented in assembly, has nothing to check.
func implementedElsewhere(t *testing.T)

func TestNotASubtestLiteral(t *testing.T) {
	a := assert.New(t)
	t.Cleanup(func() { a.True(true) })
	go func() { a.True(true) }()
	sub := func(t *testing.T) { a.True(true) }
	t.Run("literal held in a variable", sub)
	t.Run(namedCase(a))
	runner{}.Run("not testing's Run", func(t *testing.T) { a.True(true) })
}

func TestNotTestify(t *testing.T) {
	x := New(t)
	err := errors.New("x")
	msg := err.Error()
	ok := assert.True(t, true)
	t.Run("sub", func(t *testing.T) {
		x.Use()
		_ = msg
		_ = ok
		assert.True(t, true)
	})
}

func TestHeldInAField(t *testing.T) {
	h := holder{}
	h.a = assert.New(t)
	t.Run("sub", func(t *testing.T) {
		h.a.True(true)
	})
}

func BenchmarkRun(b *testing.B) {
	r := require.New(b)
	b.Run("sub", func(b *testing.B) {
		r.NoError(nil)
	})
}

// A test function held in a package-level variable is not followed.
var packageLevel = func(t *testing.T) {
	a := assert.New(t)
	t.Run("sub", func(t *testing.T) {
		a.True(true)
	})
}
