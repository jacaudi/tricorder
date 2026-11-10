package a

// Test files are read too.
type testRow struct {
	N int `json:"n,omitempty"` // want `json tag on N uses omitempty`
}
