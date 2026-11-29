// Package other imports neither count nor user, so its variables do not count.
package other

// F declares locals with both names.
func F() int {
	count, user := 1, 2
	return count + user
}
