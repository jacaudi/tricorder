package a

import (
	"log"
	"os"
	"runtime"
	"sync"
	"testing"
)

// t.Fatal and the other test-stopping calls, and runtime.Goexit, end the
// goroutine running only its deferred calls, so a lock held there stays held.
// This is runtime/crash_test.go's buildTestProg: every later call blocks.

var testprog struct {
	sync.Mutex
	dir string
}

func buildTestProg(t *testing.T) string {
	testprog.Lock() // want `^testprog.Lock is still held at the t.Fatalf on line 25; call defer testprog.Unlock\(\) right after it`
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
	s.mu.Lock() // want `^s.mu.Lock is still held at the runtime.Goexit on line 36;`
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
