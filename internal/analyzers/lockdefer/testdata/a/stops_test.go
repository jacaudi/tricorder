package a

import (
	"log"
	"os"
	"runtime"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

// t.Fatal and the other test-stopping calls, and runtime.Goexit, end the
// goroutine running only its deferred calls, so a lock held there stays held.
// This is runtime/crash_test.go's buildTestProg: every later call blocks.

var testprog struct {
	sync.Mutex
	dir string
}

func buildTestProg(t *testing.T) string {
	testprog.Lock() // want `^testprog.Lock is still held at the t.Fatalf on line 27; call defer testprog.Unlock\(\) right after it`
	if testprog.dir == "" {
		dir, err := os.MkdirTemp("", "go-build")
		if err != nil {
			t.Fatalf("failed to create temp directory: %v", err)
		}
		testprog.dir = dir
	}
	testprog.Unlock()
	return testprog.dir
}

func (s *store) goexit(k string) {
	s.mu.Lock() // want `^s.mu.Lock is still held at the runtime.Goexit on line 38;`
	if k == "" {
		runtime.Goexit()
	}
	s.mu.Unlock()
}

// A call that only records a failure is not an exit, and neither is one that
// ends the process: deferred calls do not run, so a defer would not help.

func (s *store) failsOnly(t *testing.T, k string) {
	s.mu.Lock()
	if k == "" {
		t.Error("empty key")
	}
	s.mu.Unlock()
}

func (s *store) exitsProcess(k string) {
	s.mu.Lock()
	if k == "" {
		os.Exit(1)
	}
	if k == "fatal" {
		log.Fatal("fatal key")
	}
	s.mu.Unlock()
}

// In a loop, a test stop or runtime.Goexit after the deferred unlock leaves
// the loop: Goexit runs the deferred calls (issue #15).

func (s *store) fatalAfterDeferInLoop(t *testing.T, keys []string) {
	for _, k := range keys {
		s.mu.Lock()
		defer s.mu.Unlock()
		t.Fatalf("key %s", k)
	}
}

func (s *store) goexitAfterDeferInLoop(keys []string) {
	for range keys {
		s.mu.Lock()
		defer s.mu.Unlock()
		runtime.Goexit()
	}
}

// Only a call that always stops leaves: a require assertion returns when it
// holds, and the next iteration locks again.

func (s *store) requireNoErrorAfterDeferInLoop(t *testing.T, keys []string) {
	for _, k := range keys {
		s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block; move the locked section into a function or closure that calls defer s.mu.Unlock\(\)`
		defer s.mu.Unlock()
		_, err := os.Stat(k)
		require.NoError(t, err)
	}
}

func (s *store) requireEqualAfterDeferInLoop(t *testing.T, keys []string) {
	for _, k := range keys {
		s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block; move the locked section into a function or closure that calls defer s.mu.Unlock\(\)`
		defer s.mu.Unlock()
		require.Equal(t, 1, s.m[k])
	}
}

func (s *store) requireFailNowAfterDeferInLoop(t *testing.T, keys []string) {
	for range keys {
		s.mu.Lock()
		defer s.mu.Unlock()
		require.FailNow(t, "stop")
	}
}

// A process exit leaves the loop: no later iteration runs.

func (s *store) exitAfterDeferInLoop(keys []string) {
	for range keys {
		s.mu.Lock()
		defer s.mu.Unlock()
		os.Exit(1)
	}
}

func (s *store) fatalfAfterDeferInLoop(keys []string) {
	for _, k := range keys {
		s.mu.Lock()
		defer s.mu.Unlock()
		log.Fatalf("key %s", k)
	}
}

func (s *store) exitOneBranchAfterDeferInLoop(keys []string) {
	for _, k := range keys {
		s.mu.Lock() // want `^s.mu.Lock has no matching Unlock in this block; move the locked section`
		defer s.mu.Unlock()
		if k == "" {
			os.Exit(1)
		}
	}
}

// go/cfg ends a block only at an unparenthesised call that never returns;
// one in parentheses leaves the loop too.

func (s *store) parenFatalAfterDeferInLoop(t *testing.T, keys []string) {
	for range keys {
		s.mu.Lock()
		defer s.mu.Unlock()
		(t.Fatal("x"))
	}
}

func (s *store) parenGoexitAfterDeferInLoop(keys []string) {
	for range keys {
		s.mu.Lock()
		defer s.mu.Unlock()
		(runtime.Goexit())
	}
}

func (s *store) parenLogFatalAfterDeferInLoop(keys []string) {
	for range keys {
		s.mu.Lock()
		defer s.mu.Unlock()
		(log.Fatal("x"))
	}
}

// A process exit ends the path: no later iteration locks again (issue #85).

func (s *store) exitInLoopNoDefer() {
	for {
		s.mu.Lock()
		os.Exit(1)
	}
}

// A process exit on one path releases nothing: the lock is never released
// on the path that parks forever.

func (s *store) exitOrPark(c bool) {
	s.mu.Lock() // want `^s.mu.Lock is held for good on a path that never returns \(a for with no way out, or select \{\}\); call s.mu.Unlock\(\) before that path loops or parks`
	if c {
		os.Exit(1)
	}
	select {}
}

// When every path ends the process, none holds the lock for good: a branch,
// a select whose every case ends it, or a loop left only by a process exit
// before it changes nothing.

func (s *store) branchThenExit(verbose bool) {
	s.mu.Lock()
	if verbose {
		s.m = nil
	}
	os.Exit(1)
}

func (s *store) selectExitEveryCase(sig <-chan int, errc <-chan error) {
	s.mu.Lock()
	select {
	case <-sig:
		os.Exit(0)
	case err := <-errc:
		log.Fatal(err)
	}
}

func (s *store) loopLeftByExit(ready func() bool) {
	s.mu.Lock()
	for {
		if ready() {
			os.Exit(1)
		}
		s.m = nil
	}
}
