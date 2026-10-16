package stopsvia

import "testing"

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
