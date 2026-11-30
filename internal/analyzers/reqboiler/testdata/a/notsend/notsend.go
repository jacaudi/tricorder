package notsend

import (
	"context"
	"net/http"
	"sync"
)

// A Do that is given no *http.Request is not a send: silent.

var once sync.Once

func a(ctx context.Context) (*http.Request, error) {
	once.Do(func() {})
	return http.NewRequestWithContext(ctx, http.MethodGet, "/a", nil)
}

func b(ctx context.Context) (*http.Request, error) {
	once.Do(func() {})
	return http.NewRequestWithContext(ctx, http.MethodGet, "/b", nil)
}

func c(ctx context.Context) (*http.Request, error) {
	once.Do(func() {})
	return http.NewRequestWithContext(ctx, http.MethodGet, "/c", nil)
}
