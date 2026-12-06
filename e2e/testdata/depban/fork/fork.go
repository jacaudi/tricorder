// Package fork uses the maintained YAML fork for its Node API, which go-standards §10.1 allows.
package fork

import "go.yaml.in/yaml/v3"

// Root parses src into a node tree.
func Root(src []byte) (yaml.Node, error) {
	var n yaml.Node
	err := yaml.Unmarshal(src, &n)
	return n, err
}
