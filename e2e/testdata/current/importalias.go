package fixture

import fp "path/filepath" // renamed with no collision; importalias wants the alias dropped

// ImportaliasBase returns the base name of p.
func ImportaliasBase(p string) string { return fp.Base(p) }
