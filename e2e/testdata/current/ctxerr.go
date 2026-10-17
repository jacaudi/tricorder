package fixture

import "context"

// ctxerrCount stops counting when ctx is cancelled but returns no error;
// ctxerr wants the error returned.
func ctxerrCount(ctx context.Context, items []string) int {
	n := 0
	for range items {
		if ctx.Err() != nil {
			break
		}
		n++
	}
	return n
}
