// Package up037 plants an error result that is not last (UP-37).
package up037

import "errors"

// Length returns the length of s, or an error when s is empty.
func Length(s string) (error, int) { // UP-37: error not the last result
	if s == "" {
		return errors.New("up037: empty input"), 0
	}
	return nil, len(s)
}
