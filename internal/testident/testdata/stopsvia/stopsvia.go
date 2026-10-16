package stopsvia

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func stopsvia(f any) {}

type embedsTB struct{ testing.TB }

type embedsT struct{ *testing.T }

// An unrelated type's methods are not methods of package testing.
type closer struct{}

func (closer) Close() {}

func (closer) Fatal(args ...any) {}

func methods(e embedsTB, h embedsT, t *testing.T, c closer) {
	stopsvia(e.Fatal)       // want `^stops$`
	stopsvia(e.Log)         // want `^stops$`
	stopsvia(h.Skip)        // want `^stops$`
	stopsvia(t.Fatal)       // want `^stops$`
	stopsvia(c.Close)       // want `^does not stop$`
	stopsvia(c.Fatal)       // want `^does not stop$`
	stopsvia(testing.Short) // want `^does not stop$`
}

// testify's require functions stop the test whatever their first argument;
// assert's do only through FailNow and FailNowf.
func testify(t *testing.T) {
	a := assert.New(t)
	stopsvia(require.NoError) // want `^stops$`
	stopsvia(assert.FailNow)  // want `^stops$`
	stopsvia(assert.FailNowf) // want `^stops$`
	stopsvia(a.FailNow)       // want `^stops$`
	stopsvia(assert.NoError)  // want `^does not stop$`
	stopsvia(a.NoError)       // want `^does not stop$`
}
