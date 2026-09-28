// Package up104 is not gofmt-clean on purpose.
package up104

// Add adds.
func Add(a, b int) int {
    return a+b // UP-104: spaces indentation and unspaced operator, not gofmt-clean
}
