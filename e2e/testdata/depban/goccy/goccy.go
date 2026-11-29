// Package goccy uses a second YAML library.
package goccy

import "github.com/goccy/go-yaml"

// Decode parses src into v.
func Decode(src []byte, v any) error {
	return yaml.Unmarshal(src, v)
}
