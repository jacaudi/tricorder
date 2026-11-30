package orchestrated

import (
	"context"
	"net/http"
)

// Start and Poll are API methods that Flow calls, not helpers: the helper
// is unexported. All 3 build and send inline: reported.
type Client struct{ hc *http.Client }

func (c *Client) Start(ctx context.Context) error { // want `^3 functions build and send a request inline \(\(\*Client\)\.Start, \(\*Client\)\.Poll, \(\*Client\)\.Status\);`
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "/start", nil)
	if err != nil {
		return err
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

func (c *Client) Poll(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "/poll", nil)
	if err != nil {
		return err
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

func (c *Client) Status(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/status", nil)
	if err != nil {
		return err
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

// Flow runs the device flow.
func Flow(ctx context.Context, c *Client) error {
	if err := c.Start(ctx); err != nil {
		return err
	}
	return c.Poll(ctx)
}
