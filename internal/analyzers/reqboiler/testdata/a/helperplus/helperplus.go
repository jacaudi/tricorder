package helperplus

import (
	"context"
	"io"
	"net/http"
)

// Client has a helper, call, but 3 functions still build and send inline:
// reported, the helper not counted.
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

func (c *Client) Download(ctx context.Context) (io.ReadCloser, error) { // want `^3 functions build and send a request inline \(\(\*Client\)\.Download, \(\*Client\)\.Stream, fetch\);`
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

func fetch(ctx context.Context, hc *http.Client) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/f", nil)
	if err != nil {
		return err
	}
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}
