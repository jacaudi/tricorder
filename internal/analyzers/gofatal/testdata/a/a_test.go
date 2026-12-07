package a

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sync/errgroup"
)

var errBoom = errors.New("boom")

func TestWaitGroup(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {
		t.Fatal("boom") // want `^t\.Fatal\("boom"\) inside a wg\.Go goroutine does not stop the test; it ends only this goroutine; record the failure with t\.Error and return, or send the error back to the test goroutine \(Google best practices: don't call t\.Fatal from separate goroutines\)$`
	})
	wg.Go(func() {
		if err := errBoom; err != nil {
			t.Fatalf("got %v", err) // want `^t\.Fatalf\("got %v", err\) inside a wg\.Go goroutine`
		}
		for range 2 {
			t.FailNow() // want `^t\.FailNow\(\) inside a wg\.Go goroutine`
		}
		defer t.SkipNow() // want `^t\.SkipNow\(\) inside a wg\.Go goroutine`
		t.Skip("later")   // want `^t\.Skip\("later"\) inside a wg\.Go goroutine`
	})
	wg.Go((func() {
		t.Skipf("%d", 1) // want `^t\.Skipf\("%d", 1\) inside a wg\.Go goroutine`
	}))
	wg.Wait()
}

func TestTestify(t *testing.T) {
	wg := &sync.WaitGroup{}
	r := require.New(t)
	wg.Go(func() {
		require.NoError(t, errBoom)         // want `^require\.NoError\(t, errBoom\) inside a wg\.Go goroutine`
		r.Equal(1, 2)                       // want `^r\.Equal\(1, 2\) inside a wg\.Go goroutine`
		assert.FailNow(t, "boom")           // want `^assert\.FailNow\(t, "boom"\) inside a wg\.Go goroutine`
		assert.FailNowf(t, "boom", "%d", 1) // want `^assert\.FailNowf\(t, "boom", "%d", 1\) inside a wg\.Go goroutine`
	})
	wg.Wait()
}

func TestErrgroup(t *testing.T) {
	var g errgroup.Group
	g.Go(func() error {
		t.Fatal("boom") // want `^t\.Fatal\("boom"\) inside an errgroup\.Go goroutine does not stop the test; it ends only this goroutine`
		return nil
	})
	g.TryGo(func() error {
		require.NoError(t, errBoom) // want `^require\.NoError\(t, errBoom\) inside an errgroup\.TryGo goroutine does not stop the test`
		return nil
	})
	if err := g.Wait(); err != nil {
		t.Fatal(err)
	}
}

func TestAfterFunc(t *testing.T) {
	timer := time.AfterFunc(time.Millisecond, func() {
		t.Fatal("boom") // want `^t\.Fatal\("boom"\) inside a time\.AfterFunc goroutine does not stop the test; it ends only this goroutine`
	})
	defer timer.Stop()
}

// commit f858dac: context.AfterFunc runs f in its own goroutine too.
func TestContextAfterFunc(t *testing.T) {
	stop := context.AfterFunc(t.Context(), func() {
		t.Fatal("cancelled") // want `^t\.Fatal\("cancelled"\) inside a context\.AfterFunc goroutine does not stop the test; it ends only this goroutine`
	})
	defer stop()
}

// A WaitGroup reached through a field, a testing.TB and a *testing.B are
// matched by object, whatever the names.
type runner struct{ group sync.WaitGroup }

func helper(tb testing.TB, x *runner) {
	x.group.Go(func() {
		tb.Fatal("boom") // want `^tb\.Fatal\("boom"\) inside a wg\.Go goroutine`
	})
}

// A promoted WaitGroup.Go is the same method.
type group struct{ sync.WaitGroup }

func TestPromoted(t *testing.T) {
	var x group
	x.Go(func() {
		t.Fatal("boom") // want `^t\.Fatal\("boom"\) inside a wg\.Go goroutine`
	})
	x.Wait()
}

func BenchmarkGo(b *testing.B) {
	var wg sync.WaitGroup
	wg.Go(func() {
		b.Fatal("boom") // want `^b\.Fatal\("boom"\) inside a wg\.Go goroutine`
	})
	wg.Wait()
}

// A long call prints as an ellipsis (exprident.Print).
func TestLong(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {
		require.NoError(t, errors.Join(errBoom, errBoom, errBoom)) // want `^… inside a wg\.Go goroutine`
	})
	wg.Wait()
}

// Recording a failure, logging and assert's other functions do not stop the
// test, so they are right in a goroutine.
func TestMarksOnly(t *testing.T) {
	var wg sync.WaitGroup
	a := assert.New(t)
	wg.Go(func() {
		t.Error("boom")
		t.Errorf("%d", 1)
		t.Fail()
		t.Log("boom")
		t.Logf("%d", 1)
		assert.NoError(t, errBoom)
		a.NoError(errBoom)
		a.Equal(1, 2)
		_ = require.New(t) // builds an *Assertions; only its methods stop
	})
	wg.Wait()
}

// A stop inside a nested function literal runs wherever that literal runs: a
// t.Run subtest has its own goroutine, and a go statement is vet's
// (testinggoroutine, SA2002).
func TestNested(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {
		t.Run("sub", func(t *testing.T) {
			t.Fatal("boom")
		})
		func() {
			t.Fatal("boom")
		}()
		go t.Fatal("boom")
	})
	wg.Wait()
	go func() {
		t.Fatal("boom")
	}()
}

// Only a function literal argument is checked; a named function passed to Go
// is not followed.
func TestNamed(t *testing.T) {
	var wg sync.WaitGroup
	stop := func() { t.Fatal("boom") }
	wg.Go(stop)
	wg.Wait()
	t.Fatal("boom") // outside any goroutine
}

// A Go method of another type is not sync's or errgroup's.
type pool struct{}

func (pool) Go(f func()) { f() }

func TestOtherGo(t *testing.T) {
	var p pool
	p.Go(func() {
		t.Fatal("boom")
	})
}
