package a

import "testing"

// gofmt removes the parentheses around an if condition, so this file is
// deliberately not gofmt-formatted: do not format it.
func TestParenthesisedCondition(t *testing.T) {
	for range 3 {
		err := load()
		if (err != nil) {
			t.Fatal(err)
		}
	}
}
