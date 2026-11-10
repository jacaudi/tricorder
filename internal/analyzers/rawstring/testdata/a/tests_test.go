package a

import "testing"

// Test files are checked too (D173).
func TestQuoted(t *testing.T) {
	want := "say \"hi\"" // want `string literal escapes quotes or backslashes`
	if want == "" {
		t.Fatal("empty")
	}
}
