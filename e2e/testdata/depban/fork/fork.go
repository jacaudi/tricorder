// Package fork uses the fork's v3 major, which go-standards §10.2 bans: one YAML library.
package fork

import "go.yaml.in/yaml/v3"

// Root parses src into a node tree.
func Root(src []byte) (yaml.Node, error) {
	var n yaml.Node
	err := yaml.Unmarshal(src, &n)
	return n, err
}
