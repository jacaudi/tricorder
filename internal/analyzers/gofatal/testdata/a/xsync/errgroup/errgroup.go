// Package errgroup is a minimal offline stub of golang.org/x/sync/errgroup for tests.
package errgroup

// Group mirrors errgroup.Group.
type Group struct{}

// Go mirrors errgroup.Group.Go.
func (g *Group) Go(f func() error) {}

// TryGo mirrors errgroup.Group.TryGo.
func (g *Group) TryGo(f func() error) bool { return true }

// Wait mirrors errgroup.Group.Wait.
func (g *Group) Wait() error { return nil }
