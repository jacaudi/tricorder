// Package up079 shows marshaled structs without field tags.
package up079

import (
	"encoding/json"

	"go.yaml.in/yaml/v4"
)

// User is a user record.
type User struct {
	Name string
}

// Encode returns u as JSON.
func Encode(u User) ([]byte, error) {
	return json.Marshal(u) // UP-79: json-marshaled struct has untagged exported fields
}

// EncodeYAML returns u as YAML.
func EncodeYAML(u User) ([]byte, error) {
	return yaml.Dump(u) // UP-79: yaml-marshaled struct has untagged exported fields
}

// DecodeYAML parses YAML into a User.
func DecodeYAML(data []byte) (User, error) {
	var u User
	err := yaml.Load(data, &u) // UP-79: yaml-unmarshaled struct has untagged exported fields
	return u, err
}

// DecodeNode decodes a YAML node into a User.
func DecodeNode(n *yaml.Node) (User, error) {
	var u User
	err := n.Decode(&u) // UP-79: node-decoded struct has untagged exported fields
	return u, err
}
