// Package up029 shows bool functions documented without "reports whether".
package up029

// IsEven returns true if n is even.
func IsEven(n int) bool { return n%2 == 0 } // UP-29: no "reports whether"

// IsOdd reports whether or not n is odd.
func IsOdd(n int) bool { return n%2 != 0 } // UP-29: "or not"
