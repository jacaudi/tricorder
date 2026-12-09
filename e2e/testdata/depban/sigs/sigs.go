// Package sigs uses sigs.k8s.io/yaml, which go-standards §10.1 allows for Kubernetes types.
package sigs

import "sigs.k8s.io/yaml"

// Decode parses src into v.
func Decode(src []byte, v any) error {
	return yaml.Unmarshal(src, v)
}
