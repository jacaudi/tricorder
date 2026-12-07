package a

import "context"

// commit f858dac: context.AfterFunc runs f in its own goroutine, and its stop does not
// wait for f, so registering one in a constructor is reported whether stop
// is kept or discarded.

type Watcher struct{ stop func() bool }

func NewWatcher(ctx context.Context) *Watcher {
	w := &Watcher{}
	w.stop = context.AfterFunc(ctx, func() {}) // want `^NewWatcher registers context\.AfterFunc, whose f runs in its own goroutine and whose stop does not wait for f; register it in an explicit Start/Stop \(or Close\) that calls stop and coordinates with f, or justify it with //nolint:tricorder // nogoinctor: <why> \(go-standards §13\)$`
	return w
}

func NewForgetful(ctx context.Context) *Watcher {
	_ = context.AfterFunc(ctx, func() {}) // want `^NewForgetful registers context\.AfterFunc`
	return &Watcher{}
}

// A function that is not a constructor, with defer stop(), is silent.
func watch(ctx context.Context) {
	stop := context.AfterFunc(ctx, func() {})
	defer stop()
}
