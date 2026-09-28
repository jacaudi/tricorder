// Package up046 plants a single-value type assertion (UP-46).
package up046

// AsString returns v as a string.
func AsString(v any) string {
	return v.(string) // UP-46: single-value type assertion
}
