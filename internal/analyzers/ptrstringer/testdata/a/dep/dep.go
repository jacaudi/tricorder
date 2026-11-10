// Package dep declares a type whose String is on its pointer.
package dep

// Version is a semantic version.
type Version struct{ Major, Minor int }

// String prints the version.
func (v *Version) String() string { return "v" }
