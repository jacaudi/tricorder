// Package up079 shows marshaled structs without field tags.
package up079

import (
	"encoding/json"

	"sigs.k8s.io/yaml"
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
	return yaml.Marshal(u) // UP-79: yaml-marshaled struct has untagged exported fields
}
