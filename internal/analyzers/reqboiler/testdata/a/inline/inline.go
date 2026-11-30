package inline

import (
	"context"
	"net/http"
)

// Client is an SDK client.
type Client struct{ hc *http.Client }

func (c *Client) Get(ctx context.Context) error { // want `^4 functions build and send a request inline \(\(\*Client\)\.Get, \(\*Client\)\.List, Client\.Delete and 1 more\); send every request through one unexported helper that builds it, sends it, decodes the response and wraps any error once with the operation \(go-standards §15\.1\)$`
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/x", nil)
	if err != nil {
		return err
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

func (c *Client) List(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/xs", nil)
	if err != nil {
		return err
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

func (c Client) Delete(ctx context.Context) error {
	req, err := http.NewRequest(http.MethodDelete, "/x", nil)
	if err != nil {
		return err
	}
	resp, err := c.hc.Do(req.WithContext(ctx))
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

func put(ctx context.Context, hc *http.Client) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, "/x", nil)
	if err != nil {
		return err
	}
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		return put(ctx, hc) // a call from its own body does not make put a helper
	}
	return resp.Body.Close()
}
