// Package dot calls a fmt function through a dot import.
package dot

import . "fmt"

func dotImport() {
	_ = Sprint("x") // want `^fmt Sprint$`
}
