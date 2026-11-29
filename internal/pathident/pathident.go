package pathident

import "strings"

// IsMajorVersion reports whether elem is a /vN major-version path element as
// cmd/go reads it (isVersionElement in cmd/go/internal/load/pkg.go): v and
// digits, N of 2 or more, no leading zero.
func IsMajorVersion(elem string) bool {
	if len(elem) < 2 || elem[0] != 'v' || elem[1] == '0' || elem[1] == '1' && len(elem) == 2 {
		return false
	}
	return strings.Trim(elem[1:], "0123456789") == ""
}

// Unreleased reports whether path, the module path included, has an element
// examples, tools, hack or internal: example programs, generators and helpers,
// whose main packages are not released binaries (go-standards §2, §9.2).
func Unreleased(path string) bool {
	for elem := range strings.SplitSeq(path, "/") {
		switch elem {
		case "examples", "tools", "hack", "internal":
			return true
		}
	}
	return false
}
