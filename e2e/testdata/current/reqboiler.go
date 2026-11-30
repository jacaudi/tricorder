package fixture

import (
	"context"
	"net/http"
)

func reqA(ctx context.Context, hc *http.Client) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/a", nil)
	if err != nil {
		return nil, err
	}
	return hc.Do(req)
}

func reqB(ctx context.Context, hc *http.Client) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/b", nil)
	if err != nil {
		return nil, err
	}
	return hc.Do(req)
}

func reqC(ctx context.Context, hc *http.Client) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/c", nil)
	if err != nil {
		return nil, err
	}
	return hc.Do(req)
}
