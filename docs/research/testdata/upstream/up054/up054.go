// Package up054 shows a fresh background context mid-callchain.
package up054

import "context"

// Load loads a record.
func Load(ctx context.Context, id string) error {
	_ = ctx
	return store(context.Background(), id) // UP-54: Background mid-callchain in a library
}

func store(ctx context.Context, id string) error {
	if id == "" {
		return ctx.Err()
	}
	return nil
}
