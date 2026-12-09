// Package yamlv4 uses the fork's v4 major, the one YAML library go-standards §10.1 allows.
package yamlv4

import "go.yaml.in/yaml/v4"

// Root parses src into a node tree.
func Root(src []byte) (yaml.Node, error) {
	var n yaml.Node
	err := yaml.Unmarshal(src, &n)
	return n, err
}
