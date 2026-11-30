package custom

import (
	"context"
	"net/http"
)

// Client builds requests with its own newRequest and sends them with do
// or send.
type Client struct{ hc *http.Client }

func (c *Client) newRequest(ctx context.Context, method, path string) (*http.Request, error) {
	return http.NewRequestWithContext(ctx, method, path, nil)
}

func (c *Client) do(_ context.Context, req *http.Request) error {
	resp, err := c.hc.Do(req)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

func (c *Client) A(ctx context.Context) error { // want `^3 functions build and send a request inline \(\(\*Client\)\.A, \(\*Client\)\.B, \(\*Client\)\.C\);`
	req, err := c.newRequest(ctx, http.MethodGet, "/a")
	if err != nil {
		return err
	}
	return c.do(ctx, req)
}

func (c *Client) B(ctx context.Context) error {
	req, err := c.newRequest(ctx, http.MethodGet, "/b")
	if err != nil {
		return err
	}
	return c.do(ctx, req)
}

func (c *Client) C(ctx context.Context) error {
	req, err := c.newRequest(ctx, http.MethodGet, "/c")
	if err != nil {
		return err
	}
	return c.send(req)
}

func (c *Client) send(req *http.Request) error { return c.do(req.Context(), req) }
