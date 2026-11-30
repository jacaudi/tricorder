package helperstream

import (
	"context"
	"io"
	"net/http"
)

// Client sends through call, its helper; Download and Stream need the raw
// body, so they build and send inline. The helper is not counted: silent.
type Client struct{ hc *http.Client }

func (c *Client) call(ctx context.Context, path string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, path, nil)
	if err != nil {
		return err
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

func (c *Client) Get(ctx context.Context) error  { return c.call(ctx, "/a") }
func (c *Client) List(ctx context.Context) error { return c.call(ctx, "/b") }

func (c *Client) Download(ctx context.Context) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/dl", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

func (c *Client) Stream(ctx context.Context) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/stream", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}
