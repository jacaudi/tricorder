// Package preventive holds one probe per preventive linter (SR-17).
package preventive

import (
	"context"
	"io"
	"net/http"
	"time"

	"golang.org/x/exp/slices"
)

// Access reads like "user" but RLO-reverses its tail (bidichk).
const Access = "user ‮ nimda"

// Silence reassigns another package's sentinel (reassign).
func Silence() {
	io.EOF = nil
}

// Wait multiplies a Duration by a Duration (durationcheck).
func Wait(d time.Duration) time.Duration {
	return d * time.Second
}

// Has uses x/exp where the stdlib has the same function (exptostd).
func Has(s []string, v string) bool {
	return slices.Contains(s, v)
}

// Fetch spells the method as a literal (usestdlibvars).
func Fetch(ctx context.Context, url string) (*http.Request, error) {
	return http.NewRequestWithContext(ctx, "GET", url, http.NoBody)
}

// Naïve has a non-ASCII identifier (asciicheck).
func Naïve() {}
