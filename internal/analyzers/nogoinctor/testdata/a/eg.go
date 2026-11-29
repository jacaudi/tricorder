package a

import "golang.org/x/sync/errgroup"

func NewGroup() *errgroup.Group {
	g := &errgroup.Group{}
	g.Go(func() error { return nil }) // want `NewGroup starts a goroutine via errgroup.Group.Go`
	return g
}

func NewTry() *errgroup.Group {
	g := &errgroup.Group{}
	g.TryGo(func() error { return nil }) // want `^NewTry starts a goroutine via errgroup\.Group\.TryGo; expose Start\(ctx\)/Stop\(\) instead \(go-standards §13\)$`
	return g
}
