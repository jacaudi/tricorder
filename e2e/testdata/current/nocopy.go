package fixture

import "strings"

// nocopyJoin copies a strings.Builder; nocopy wants a pointer.
func nocopyJoin(sb *strings.Builder) string {
	c := *sb
	return c.String()
}
