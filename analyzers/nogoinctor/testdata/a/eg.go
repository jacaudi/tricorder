package a

import "golang.org/x/sync/errgroup"

func NewGroup() *errgroup.Group {
	g := &errgroup.Group{}
	g.Go(func() error { return nil }) // want `NewGroup starts a goroutine via errgroup.Group.Go`
	return g
}
