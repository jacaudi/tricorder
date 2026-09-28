// Package up052 shows context.Context stored in struct fields.
package up052

import (
	"context"
	"time"
)

// Client calls a remote service.
type Client struct {
	ctx context.Context // UP-52: context in a struct field
}

// Options configures a call.
type Options struct {
	Timeout time.Duration
	Context context.Context // UP-52: context in an option struct
}

// Do performs the call.
func (c *Client) Do(o Options) error {
	if err := o.Context.Err(); err != nil {
		return err
	}
	return c.ctx.Err()
}
