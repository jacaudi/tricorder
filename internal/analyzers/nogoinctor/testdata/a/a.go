package a

import (
	"sync"
	"time"
)

type Worker struct{ wg sync.WaitGroup }

func NewWorker() *Worker {
	w := &Worker{}
	go w.loop() // want `NewWorker starts a goroutine; expose Start`
	return w
}

func NewPool() *Worker {
	w := &Worker{}
	w.wg.Go(w.loop) // want `NewPool starts a goroutine via sync.WaitGroup.Go`
	return w
}

func newTimer() *time.Timer {
	return time.AfterFunc(time.Second, func() {}) // want `^newTimer registers time\.AfterFunc, whose f runs in its own goroutine and whose Timer\.Stop does not wait for f; register it in an explicit Start/Stop \(or Close\) that calls Stop and coordinates with f, or justify it with //nolint:tricorder // nogoinctor: <why> \(go-standards §13\)$`
}

func NewLazy() func() {
	return func() { go func() {}() }
}

func Newsletter() { go func() {}() }

func (w *Worker) Start() { go w.loop() }

type Builder struct{}

func (b *Builder) Build() *Worker {
	w := &Worker{}
	go w.loop() // want `Build starts a goroutine`
	return w
}

func Build() { go func() {}() }

type Factory struct{}

func (Factory) NewWorker() { go func() {}() }

func (w *Worker) loop() {}
