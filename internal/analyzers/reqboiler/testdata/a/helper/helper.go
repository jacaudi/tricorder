package helper

import (
	"context"
	"net/http"
)

// Client sends every request through call, the one function that builds
// and sends: silent.
type Client struct{ hc *http.Client }

func (c *Client) call(ctx context.Context, method, path string) error {
	req, err := http.NewRequestWithContext(ctx, method, path, nil)
	if err != nil {
		return err
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

func (c *Client) A(ctx context.Context) error { return c.call(ctx, http.MethodGet, "/a") }
func (c *Client) B(ctx context.Context) error { return c.call(ctx, http.MethodGet, "/b") }
func (c *Client) C(ctx context.Context) error { return c.call(ctx, http.MethodGet, "/c") }
func (c *Client) D(ctx context.Context) error { return c.call(ctx, http.MethodGet, "/d") }
