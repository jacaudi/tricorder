// Package up022 shows unnecessary import renames.
package up022

import (
	fp "path/filepath" // UP-22: alias with no collision
	strings "strings"  // UP-22: redundant alias equal to package name
)

// Base upper-cases the base name.
func Base(p string) string { return strings.ToUpper(fp.Base(p)) }
