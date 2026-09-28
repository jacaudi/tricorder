// Package up043 plants errors distinguished by their string (UP-43).
package up043

import "strings"

// IsNotFound reports whether err is a not-found error.
func IsNotFound(err error) bool {
	return err.Error() == "not found" // UP-43: string equality on err.Error()
}

// IsTimeout reports whether err is a timeout error.
func IsTimeout(err error) bool {
	return strings.Contains(err.Error(), "timeout") // UP-43: substring match on err.Error()
}
