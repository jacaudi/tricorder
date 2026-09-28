// Package up080 shows interface{} instead of any.
package up080

import "fmt"

// Dump formats v.
func Dump(v interface{}) string { // UP-80: interface{} instead of any
	return fmt.Sprint(v)
}
