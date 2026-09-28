// Package up017 shows a local variable shadowing an imported package.
package up017

import "net/url"

// Host returns the host of raw.
func Host(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	return u.Host, nil
}

// Suffix appends a slash.
func Suffix(raw string) string {
	url := raw + "/" // UP-17: local var shadows imported package url
	return url
}
