package up079

import "sigs.k8s.io/yaml"

// DecodeK8s parses YAML into a User through its json tags.
func DecodeK8s(data []byte) (User, error) {
	var u User
	err := yaml.Unmarshal(data, &u) // UP-79: sigs-unmarshaled struct has untagged exported fields
	return u, err
}

// DecodeK8sStrict parses YAML into a User, rejecting unknown fields.
func DecodeK8sStrict(data []byte) (User, error) {
	var u User
	err := yaml.UnmarshalStrict(data, &u) // UP-79: strictly sigs-unmarshaled struct has untagged exported fields
	return u, err
}
