//go:build go1.24

package a

// A file constrained to Go 1.24 has that language version.
type Gated struct {
	N int `json:"n,omitempty"` // want `json tag on N uses omitempty on a int field`
}
