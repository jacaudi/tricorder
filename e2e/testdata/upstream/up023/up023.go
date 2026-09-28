// Package up023 shows import groups that are not separated and not stdlib-first.
package up023

import (
	"example.com/upstream/up023/depa" // UP-23: stdlib group not first

	"example.com/upstream/up023/depb" // UP-23: stdlib and non-stdlib in one group
	"strings"
)

// Names lists the helper package names.
func Names() []string {
	return []string{depa.Name(), strings.ToUpper(depb.Name())}
}
