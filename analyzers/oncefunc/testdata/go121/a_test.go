package a

import (
	"sync"
	"testing"
)

// _test.go files are not checked: a test can stop inside a Do literal in
// ways no type shows (a closure, require.New(t) made outside it, a suite's
// s.Require()), and the Once functions turn the runtime.Goexit that t.Skip
// and t.Fatal call into panic(nil). Outside a test file this is reported.
var (
	fixtureOnce sync.Once
	fixture     *Config
)

func sharedFixture() *Config {
	fixtureOnce.Do(func() { fixture = load() })
	return fixture
}

func TestFixture(t *testing.T) {
	if sharedFixture() == nil {
		t.Fatal("nil fixture")
	}
}
