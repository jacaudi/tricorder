// Package yamlv2 uses the fork's v2 major, which go-standards §10.2 bans.
package yamlv2

import "go.yaml.in/yaml/v2"

// Decode parses src into v.
func Decode(src []byte, v any) error {
	return yaml.Unmarshal(src, v)
}
