// Package up076 shows embedded fields out of place.
package up076

import "net/http"

// Client wraps an HTTP client.
type Client struct {
	Name        string
	http.Client // UP-76: embedded field not first
}

// Server wraps an HTTP server.
type Server struct {
	http.Server // UP-76: no blank line after the embedded field
	Name        string
}
