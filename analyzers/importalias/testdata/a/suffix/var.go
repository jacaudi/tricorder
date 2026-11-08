// Package suffix renames an import to avoid a local identifier.
package suffix

import s "strings" // want `^alias s avoids a local name; call it stringspkg \(Google style: import renaming\)$`

// V declares a local that shadows the package.
func V() string {
	strings := "x"
	return s.ToUpper(strings)
}
