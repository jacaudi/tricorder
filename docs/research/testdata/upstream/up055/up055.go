// Package up055 shows a context-taking function without an error result.
package up055

import "context"

// Count counts items until the context ends.
func Count(ctx context.Context, items []string) int { // UP-55: takes ctx, returns no error
	n := 0
	for range items {
		if ctx.Err() != nil {
			break
		}
		n++
	}
	return n
}
