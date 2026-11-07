// Package json has the name of encoding/json and another import path.
package json

// Marshal is not encoding/json's.
func Marshal(v any) ([]byte, error) { return nil, nil }
