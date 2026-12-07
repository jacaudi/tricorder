// Package subtestfix holds subtest names with spaces for the subtestname
// --fix e2e test (commit a03a82e).
package subtestfix

import "testing"

func TestNames(t *testing.T) {
	t.Run("has space", func(t *testing.T) {})
	t.Run("say \"hi\" now", func(t *testing.T) {})
	tests := []struct{ name string }{{name: "row one"}, {name: "row two"}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {})
	}
}
