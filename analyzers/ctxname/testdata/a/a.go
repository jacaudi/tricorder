package a

import "context"

func good(ctx context.Context) {}

func blank(_ context.Context) {}

func unnamed(context.Context) {}

func bad(c context.Context) {} // want `context.Context parameter "c" is not named ctx`

func badSecond(n int, parent context.Context) {} // want `context.Context parameter "parent" is not named ctx`

func two(a, b context.Context) {}

type T struct{}

func (T) method(c context.Context) {} // want `context.Context parameter "c" is not named ctx`

var lit = func(c context.Context) {} // want `context.Context parameter "c" is not named ctx`

func shadow(ctx context.Context) {
	f := func(ctx context.Context) {}
	f(ctx)
}

type iface interface {
	Do(c context.Context)
}

type fn func(c context.Context)

type aliasCtx = context.Context

func viaAlias(c aliasCtx) {} // want `context.Context parameter "c" is not named ctx`
