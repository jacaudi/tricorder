package main

import "context"

// main is not library code: a constructor here, and main itself, are silent.
func NewCanceller(ctx context.Context) func() bool { return context.AfterFunc(ctx, func() {}) }

func run() {
	stop := context.AfterFunc(context.Background(), func() {})
	defer stop()
}
