// Package archived uses the archived YAML module.
package archived

import "gopkg.in/yaml.v3"

// Root parses src into a node tree.
func Root(src []byte) (yaml.Node, error) {
	var n yaml.Node
	err := yaml.Unmarshal(src, &n)
	return n, err
}
